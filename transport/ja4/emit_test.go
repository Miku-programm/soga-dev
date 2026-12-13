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
	"sync"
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

// collect 安装一个收集事件的出口，测试结束时恢复为关闭。
func collect(t *testing.T) func() []Event {
	t.Helper()
	var mu sync.Mutex
	var events []Event
	SetSink(func(e Event) { mu.Lock(); events = append(events, e); mu.Unlock() })
	t.Cleanup(func() { SetSink(nil) })
	return func() []Event { mu.Lock(); defer mu.Unlock(); return append([]Event(nil), events...) }
}

func waitEvents(t *testing.T, events func() []Event, n int) []Event {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for len(events()) < n && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	got := events()
	if len(got) != n {
		t.Fatalf("got %d events, want %d: %+v", len(got), n, got)
	}
	return got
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

// 握手时只登记不写出；上层认证出用户后调用 Report 才写出，且只写出一次。
func TestPendingRecordIsCompletedWithUser(t *testing.T) {
	events := collect(t)
	config := &tls.Config{Certificates: []tls.Certificate{selfSigned(t)}}
	original := 0
	config.GetConfigForClient = func(*tls.ClientHelloInfo) (*tls.Config, error) { original++; return nil, nil }
	Instrument(config)
	Instrument(config) // 多个监听共用同一配置时不能重复包裹
	l := NewTLSListener(listen(t), config)
	port := l.Addr().(*net.TCPAddr).Port

	type observed struct {
		isTLS                  bool
		before, after, wrapped *Pending
		opaque                 *Pending
		emittedBeforeReport    int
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
		o.emittedBeforeReport = len(events())
		o.after.Report(42)
		o.after.Report(7) // 多路复用连接上的后续认证不再重复写出
		o.opaque.Report(1)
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
	if o.emittedBeforeReport != 0 {
		t.Fatal("record written before authentication result")
	}
	got := waitEvents(t, events, 1)[0]
	if got.UserID != 42 || got.Security != "tls" || got.ServerName != "example.test" || got.Time.IsZero() ||
		!fingerprintPattern.MatchString(got.Fingerprint) || got.Fingerprint[3] != 'd' || got.Fingerprint[8:10] != "h2" ||
		got.Local.(*net.TCPAddr).Port != port || got.Remote.(*net.TCPAddr).Port == 0 || got.Fingerprint != o.after.Fingerprint() {
		t.Fatalf("event %+v", got)
	}
	if original != 1 {
		t.Fatalf("original GetConfigForClient called %d times", original)
	}
}

// 握手后没有任何一层认领的连接（什么都不发的探测）由定时器兜底，按未认证写出。
func TestUnclaimedRecordIsWrittenWithoutUser(t *testing.T) {
	old := unclaimedTimeout
	unclaimedTimeout = 50 * time.Millisecond
	defer func() { unclaimedTimeout = old }()
	events := collect(t)
	config := &tls.Config{Certificates: []tls.Certificate{selfSigned(t)}}
	Instrument(config)
	l := NewTLSListener(listen(t), config)
	go func() {
		c, err := l.Accept()
		if err == nil {
			c.(*tls.Conn).Handshake()
			c.Close()
		}
	}()
	client, err := tls.Dial("tcp", l.Addr().String(), &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		t.Fatal(err)
	}
	client.Close()
	got := waitEvents(t, events, 1)[0]
	if got.UserID != 0 || !fingerprintPattern.MatchString(got.Fingerprint) || got.Fingerprint[3] != 'i' || got.Fingerprint[8:10] != "00" || got.ServerName != "" {
		t.Fatalf("event %+v", got)
	}
	time.Sleep(120 * time.Millisecond)
	if n := len(events()); n != 1 {
		t.Fatalf("%d events", n)
	}
}

// http.Server.ServeTLS 克隆配置并在内部建立 TLS（h2 的用法）：记录经 WrapListener 的连接登记，
// 处理函数里经请求上下文找回并补上用户。
func TestWrappedListenerThroughHTTPServer(t *testing.T) {
	events := collect(t)
	config := &tls.Config{Certificates: []tls.Certificate{selfSigned(t)}}
	Instrument(config)
	server := &http.Server{
		TLSConfig:   config,
		ConnContext: ConnContext,
		Handler:     http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { FromContext(r.Context()).Report(7) }),
	}
	inner := listen(t)
	go server.ServeTLS(WrapListener(inner), "", "")
	defer server.Close()
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, ForceAttemptHTTP2: true}}
	for i := 0; i < 2; i++ { // 同一条连接上的第二个请求不再写出
		response, err := client.Get("https://" + inner.Addr().String() + "/")
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
	}
	got := waitEvents(t, events, 1)[0]
	if got.UserID != 7 || !fingerprintPattern.MatchString(got.Fingerprint) || got.Fingerprint[8:10] != "h2" {
		t.Fatalf("event %+v", got)
	}
	if FromContext(context.Background()) != nil {
		t.Fatal("context without a connection must yield nil")
	}
}

// 关闭出口后回调仍留在配置上，但不再登记，握手照常。
func TestDisabledSinkRecordsNothing(t *testing.T) {
	events := collect(t)
	SetSink(nil)
	if Enabled() {
		t.Fatal("still enabled")
	}
	config := &tls.Config{Certificates: []tls.Certificate{selfSigned(t)}}
	Instrument(config)
	l := NewTLSListener(listen(t), config)
	seen := make(chan *Pending, 1)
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
	if p := <-seen; p != nil || len(events()) != 0 {
		t.Fatalf("pending=%v events=%d", p, len(events()))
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
