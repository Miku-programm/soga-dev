package ja4

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"io"
	"math/big"
	"net"
	"net/http"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

var fingerprintPattern = regexp.MustCompile(`^t1[23][di]\d{4}[0-9a-z]{2}_[0-9a-f]{12}_[0-9a-f]{12}$`)

func selfSigned(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), DNSNames: []string{"example.test"}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l
}

// enable 打开记录，测试结束时恢复为关闭。
func enable(t *testing.T) {
	t.Helper()
	SetEnabled(true)
	t.Cleanup(func() { SetEnabled(false) })
}

type rawConnWrapper struct{ inner net.Conn }

func (w *rawConnWrapper) GetRawConn() net.Conn             { return w.inner }
func (w *rawConnWrapper) Read([]byte) (int, error)         { return 0, io.EOF }
func (w *rawConnWrapper) Write(p []byte) (int, error)      { return len(p), nil }
func (w *rawConnWrapper) Close() error                     { return nil }
func (w *rawConnWrapper) LocalAddr() net.Addr              { return nil }
func (w *rawConnWrapper) RemoteAddr() net.Addr             { return nil }
func (w *rawConnWrapper) SetDeadline(time.Time) error      { return nil }
func (w *rawConnWrapper) SetReadDeadline(time.Time) error  { return nil }
func (w *rawConnWrapper) SetWriteDeadline(time.Time) error { return nil }

// 嵌入 net.Conn 接口但不暴露下层：链在这里断开，应得到 nil 而不是 panic。
type opaqueConn struct{ net.Conn }

// 握手时把指纹等信息记在连接上，上层认证出用户后沿着连接的包装链取回。
func TestRecordIsAttachedToConnection(t *testing.T) {
	enable(t)
	config := &tls.Config{Certificates: []tls.Certificate{selfSigned(t)}}
	original := 0
	config.GetConfigForClient = func(*tls.ClientHelloInfo) (*tls.Config, error) { original++; return nil, nil }
	Instrument(config)
	Instrument(config) // 多个监听共用同一配置时不能重复包裹
	l := NewTLSListener(listen(t), config)
	port := l.Addr().(*net.TCPAddr).Port

	type observed struct {
		isTLS                          bool
		before, after, wrapped, opaque *Record
		first, second                  bool
	}
	done := make(chan observed, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			done <- observed{}
			return
		}
		defer c.Close()
		var o observed
		_, o.isTLS = c.(*tls.Conn)
		o.before = Of(c)
		io.ReadFull(c, make([]byte, 1))
		o.after = Of(c)
		o.wrapped = Of(&rawConnWrapper{&rawConnWrapper{c}})
		o.opaque = Of(&opaqueConn{c})
		o.first, o.second = o.after.FirstUse(), o.after.FirstUse()
		done <- o
	}()
	client, err := tls.Dial("tcp", l.Addr().String(), &tls.Config{InsecureSkipVerify: true, ServerName: "example.test", NextProtos: []string{"h2"}})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.Write([]byte("x"))
	o := <-done
	if !o.isTLS {
		t.Fatal("listener must return *tls.Conn")
	}
	if o.before != nil || o.after == nil || o.wrapped != o.after || o.opaque != nil {
		t.Fatalf("lookup: before=%v after=%v wrapped=%v opaque=%v", o.before, o.after, o.wrapped, o.opaque)
	}
	if !o.first || o.second || o.opaque.FirstUse() {
		t.Fatal("FirstUse must be true exactly once and false on nil")
	}
	got := o.after
	if got.Security != "tls" || got.ServerName != "example.test" || got.Time.IsZero() ||
		!fingerprintPattern.MatchString(got.Fingerprint) || got.Fingerprint[3] != 'd' || got.Fingerprint[8:10] != "h2" ||
		got.Local.(*net.TCPAddr).Port != port || got.Remote.(*net.TCPAddr).Port == 0 {
		t.Fatalf("record %+v", got)
	}
	if original != 1 {
		t.Fatalf("original GetConfigForClient called %d times", original)
	}
}

// http.Server.ServeTLS 克隆配置并在内部建立 TLS（h2 的用法）：信息经 WrapListener 的连接记下，
// 处理函数里经请求上下文取回。
func TestWrappedListenerThroughHTTPServer(t *testing.T) {
	enable(t)
	config := &tls.Config{Certificates: []tls.Certificate{selfSigned(t)}}
	Instrument(config)
	seen := make(chan *Record, 1)
	server := &http.Server{
		TLSConfig:   config,
		ConnContext: ConnContext,
		Handler:     http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { seen <- FromContext(r.Context()) }),
	}
	inner := listen(t)
	go server.ServeTLS(WrapListener(inner), "", "")
	defer server.Close()
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, ForceAttemptHTTP2: true}}
	response, err := client.Get("https://" + inner.Addr().String() + "/")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if got := <-seen; got == nil || !fingerprintPattern.MatchString(got.Fingerprint) || got.Fingerprint[8:10] != "h2" {
		t.Fatalf("record %+v", got)
	}
	if FromContext(context.Background()) != nil {
		t.Fatal("context without a connection must yield nil")
	}
}

// 关闭后回调仍留在配置上，但不再记录，握手照常。
func TestDisabledRecordsNothing(t *testing.T) {
	if Enabled() {
		t.Fatal("enabled by default")
	}
	config := &tls.Config{Certificates: []tls.Certificate{selfSigned(t)}}
	Instrument(config)
	l := NewTLSListener(listen(t), config)
	seen := make(chan *Record, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			seen <- nil
			return
		}
		c.(*tls.Conn).Handshake()
		seen <- Of(c)
		c.Close()
	}()
	client, err := tls.Dial("tcp", l.Addr().String(), &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		t.Fatal(err)
	}
	client.Close()
	if r := <-seen; r != nil {
		t.Fatalf("record %+v", r)
	}
}

func TestCleanServerName(t *testing.T) {
	if got := CleanServerName("www.example.com"); got != "www.example.com" {
		t.Fatal(got)
	}
	if got := CleanServerName(strings.Repeat("a", 300)); len(got) != 255 {
		t.Fatal(len(got))
	}
	if got := CleanServerName("a b\r\n|\"\x7f\xffc"); got != "a?b??????c" {
		t.Fatalf("%q", got)
	}
}

// 连接被回收后登记表里的条目要被清掉，握手失败、从未被上层读取的连接也一样。
func TestTrackedEntriesAreReleased(t *testing.T) {
	config := &tls.Config{Certificates: []tls.Certificate{selfSigned(t)}}
	Instrument(config)
	l := NewTLSListener(listen(t), config)
	count := func() (n int) { tracked.Range(func(any, any) bool { n++; return true }); return }
	base := count()
	for i := 0; i < 20; i++ {
		go func() {
			if c, err := net.Dial("tcp", l.Addr().String()); err == nil {
				c.Close() // 不发送 ClientHello
			}
		}()
		c, err := l.Accept()
		if err != nil {
			t.Fatal(err)
		}
		c.Close()
	}
	deadline := time.Now().Add(5 * time.Second)
	for count() > base && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(20 * time.Millisecond)
	}
	if n := count(); n > base {
		t.Fatalf("%d tracked connections leaked", n-base)
	}
}
