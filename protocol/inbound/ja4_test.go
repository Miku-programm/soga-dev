package inbound

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	C "recovered.local/soga/config"
	Q "recovered.local/soga/panel/registry"
	L "recovered.local/soga/panel/types"
	R "recovered.local/soga/reality"
	CA "recovered.local/soga/util/rtx"
)

// accessRow 是写入 ClickHouse 访问日志表的一行（ja4_clickhouse 打开时带 ja4 列）。
type accessRow struct {
	Time     int64   `json:"time"`
	Network  string  `json:"network"`
	NodeID   int     `json:"node_id"`
	UserID   int64   `json:"user_id"`
	UserIP   string  `json:"user_ip"`
	DestPort int     `json:"dest_port"`
	JA4      *string `json:"ja4"`
}

var ja4RowPattern = regexp.MustCompile(`^t1[23]d\d{4}[0-9a-z]{2}_[0-9a-f]{12}_[0-9a-f]{12}$`)

// ja4Fixture 起一个本地假 ClickHouse，并加载"访问日志写 ClickHouse + 两个 JA4 开关都打开"的配置。
// 返回的函数等到至少 n 行后，返回目前收到的全部访问日志行。
func ja4Fixture(t *testing.T) func(n int) []accessRow {
	t.Helper()
	var mu sync.Mutex
	var lines []string
	clickhouse := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if q := r.URL.Query().Get("query"); q != "" {
			if !strings.Contains(q, "dest_port, ja4)") {
				t.Errorf("insert without ja4 column: %s", q)
			}
			mu.Lock()
			lines = append(lines, strings.Split(strings.TrimRight(string(body), "\n"), "\n")...)
			mu.Unlock()
		}
	}))
	t.Cleanup(clickhouse.Close)
	path := filepath.Join(t.TempDir(), "soga.conf")
	conf := "listen=127.0.0.1\ndy_limit_enable=false\nlog_file=false\nban_private_ip=false\nforbidden_bit_torrent=false\ntcp_timeout=1\nudp_timeout=1\n" +
		"access_log_enable=true\naccess_log_mode=clickhouse\naccess_log_clickhouse_addr=" + clickhouse.URL + "\nja4_logs_enable=true\nja4_clickhouse=true\n"
	if err := os.WriteFile(path, []byte(conf), 0600); err != nil {
		t.Fatal(err)
	}
	C.MkwNWciPHS(path)
	if err := C.TvBECnD9fM6(); err != nil {
		t.Fatal(err)
	}
	if logs, remote := C.JA4Settings(); !logs || !remote {
		t.Fatal("ja4 settings not loaded")
	}
	return func(n int) []accessRow {
		t.Helper()
		var got []string
		deadline := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline) {
			mu.Lock()
			got = append([]string(nil), lines...)
			mu.Unlock()
			if len(got) >= n {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		// 多等一个刷新周期，确认没有多出来的行（例如认证失败的连接不应产生任何记录）。
		time.Sleep(1200 * time.Millisecond)
		mu.Lock()
		got = append([]string(nil), lines...)
		mu.Unlock()
		t.Logf("clickhouse access log rows:\n%s", strings.Join(got, "\n"))
		rows := make([]accessRow, len(got))
		for i, line := range got {
			if err := json.Unmarshal([]byte(line), &rows[i]); err != nil {
				t.Fatalf("%v: %s", err, line)
			}
			if rows[i].Time == 0 || rows[i].Network != "tcp" || rows[i].NodeID != 32 || rows[i].UserID != 9 || rows[i].UserIP != "127.0.0.1" || rows[i].JA4 == nil {
				t.Fatalf("unexpected row %s", line)
			}
		}
		return rows
	}
}

// REALITY：通过 REALITY 认证且 VLESS 认证成功的用户，访问日志行带上它的 JA4；
// VLESS 认证失败的、以及不是 REALITY 客户端而被转发到伪装站的连接，不产生任何记录。
func TestJA4RealityUserFingerprint(t *testing.T) {
	if !vlessFixtureProcess(t) {
		return
	}
	rows := ja4Fixture(t)
	cert, pemKey := hysteriaFixtureCertificate(t)
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	dest := nativeRealityDestination(t)
	node := &L.Wr5SVP{EMlXEc: 32, I3k4JnNp7nB: cert, XATiVun: pemKey, Ck6DxjB: L.VkkFLH{XmIaPj3CzOF: "tcp", WAdJ4ftdZFk: "reality",
		BANVIZ72wh: []string{"hysteria"}, CrS6C1: base64.RawURLEncoding.EncodeToString(key.Bytes()), IqSfNzea: dest, DxKJ7lSe3m8F: []string{"0102030405060708"}}}
	core, err := oHr1LeATmS(&DV_XPJ4z0{Dmpl48sXM: context.Background(), HG5k0365: &Q.D5gTIZ5aVg{H47AzZsYHB1N: node, VTme1SuHL6i_: L.Sxcf3wu3L{panelVless(9, "11111111-1111-4111-8111-111111111111")}}})
	if err != nil {
		t.Fatal(err)
	}
	v := core.(*KHonGaqbIy_6)
	defer v.Stop()
	v.jfLH8mvq5e03.Store(uint32(CA.C5Jff5vs0()))
	if err = v.Start(); err != nil {
		t.Fatal(err)
	}
	probeKey := dest + " hysteria 2"
	defer R.GlobalPostHandshakeRecordsLens.Delete(probeKey)
	for until := time.Now().Add(4 * time.Second); ; time.Sleep(time.Millisecond) {
		if val, ok := R.GlobalPostHandshakeRecordsLens.Load(probeKey); ok {
			if _, ok = val.([]int); ok {
				break
			}
		}
		if time.Now().After(until) {
			t.Fatal("probe not ready")
		}
	}
	addr := v.kX5i8U[0].Addr().String()

	// 1. REALITY 认证通过，但 VLESS 用户不存在：不记录。
	c := nativeRealityClient(t, addr, key)
	c.Write(make([]byte, 17))
	c.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	c.Read(make([]byte, 1))
	c.Close()

	// 2. 普通 TLS 客户端（不是 REALITY 客户端），被转发到伪装站：不记录。
	plain, err := tls.DialWithDialer(&net.Dialer{Timeout: 2 * time.Second}, "tcp", addr, &tls.Config{ServerName: "hysteria", InsecureSkipVerify: true, MinVersion: tls.VersionTLS13})
	if err != nil {
		t.Fatal(err)
	}
	plain.Close()

	// 3. REALITY 认证通过，VLESS 认证成功。
	targetPort, done := trojanMatrixTarget(t, false)
	wire, want := vlessMatrixWire(false, targetPort)
	c = nativeRealityClient(t, addr, key)
	if _, err = c.Write(wire); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len(want))
	if _, err = io.ReadFull(c, got); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("response %x %v", got, err)
	}
	select {
	case err = <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("target not reached")
	}
	c.Close()

	all := rows(1)
	if len(all) != 1 || all[0].DestPort != targetPort {
		t.Fatalf("%d rows, want exactly the authenticated session", len(all))
	}
	// 测试客户端用 uTLS 模拟 Chrome：15 个套件、ALPN 为 h2，套件哈希是 Chrome 广为人知的 8daaf6152771。
	if fp := *all[0].JA4; !strings.HasPrefix(fp, "t13d15") || fp[8:10] != "h2" || !strings.Contains(fp, "_8daaf6152771_") {
		t.Errorf("fingerprint %q does not look like Chrome", fp)
	}
}

// 五种监听装配下，经 TLS 接入的用户会话在访问日志行里带上 JA4；明文接入的会话该列为空；
// 认证失败的探测不产生任何记录。客户端沿用传输矩阵测试的独立实现（Go 标准库 TLS）。
func TestJA4UserFingerprintInAccessLog(t *testing.T) {
	if !vlessFixtureProcess(t) {
		return
	}
	runtime.GOMAXPROCS(1)
	rows := ja4Fixture(t)
	cert, key := hysteriaFixtureCertificate(t)
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(cert)) {
		t.Fatal("certificate")
	}
	type run struct {
		network   string
		encrypted bool
	}
	runs := []run{{"tcp", true}, {"ws", true}, {"h2", true}, {"grpc", true}, {"xhttp", true}, {"tcp", false}}
	targets := map[int]run{}
	for _, r := range runs {
		t.Run(fmt.Sprintf("%s/tls=%t", r.network, r.encrypted), func(t *testing.T) {
			probe, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			port := probe.Addr().(*net.TCPAddr).Port
			addr := probe.Addr().String()
			probe.Close()
			security := "none"
			if r.encrypted {
				security = "tls"
			}
			node := &L.Wr5SVP{EMlXEc: 32, I3k4JnNp7nB: cert, XATiVun: key, Ck6DxjB: L.VkkFLH{GJtOdKOWBiFP: port, XmIaPj3CzOF: L.BoulTn31(r.network), WAdJ4ftdZFk: L.D7FHIoaa8s4a(security), Nd3mBux1: "/native", J1efyloFyhk: "native.Tunnel"}}
			core, err := oHr1LeATmS(&DV_XPJ4z0{Dmpl48sXM: context.Background(), HG5k0365: &Q.D5gTIZ5aVg{H47AzZsYHB1N: node, VTme1SuHL6i_: L.Sxcf3wu3L{panelVless(9, "11111111-1111-4111-8111-111111111111")}}})
			if err != nil {
				t.Fatal(err)
			}
			v := core.(*KHonGaqbIy_6)
			defer v.Stop()
			v.jfLH8mvq5e03.Store(uint32(CA.C5Jff5vs0()))
			if err = v.Start(); err != nil {
				t.Fatal(err)
			}
			if r.network == "tcp" && r.encrypted {
				// 先模拟一次探测：TLS 握手成功但 VLESS 认证失败。不应产生任何记录，服务继续正常。
				c, err := tls.Dial("tcp", addr, &tls.Config{RootCAs: roots, ServerName: "hysteria"})
				if err != nil {
					t.Fatal(err)
				}
				c.Write(make([]byte, 17))
				c.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
				c.Read(make([]byte, 1))
				c.Close()
			}
			targetPort, done := trojanMatrixTarget(t, false)
			targets[targetPort] = r
			wire, want := vlessMatrixWire(false, targetPort)
			got := trojanMatrixExchange(t, r.network, r.encrypted, addr, &tls.Config{RootCAs: roots, ServerName: "hysteria"}, wire, len(want))
			if !bytes.Equal(got, want) {
				t.Fatalf("native target response %x != %x", got, want)
			}
			select {
			case err = <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("target not reached")
			}
		})
	}
	if t.Failed() {
		return
	}
	got := rows(len(runs))
	if len(got) != len(runs) {
		t.Fatalf("%d rows, want %d (one per user session, none for the failed probe)", len(got), len(runs))
	}
	seen := map[run]bool{}
	for _, row := range got {
		r, known := targets[row.DestPort]
		if !known || seen[r] {
			t.Fatalf("unexpected or duplicate row %+v", row)
		}
		seen[r] = true
		fp := *row.JA4
		switch {
		case !r.encrypted:
			if fp != "" {
				t.Errorf("%v: plaintext session must have an empty ja4, got %q", r, fp)
			}
		case !ja4RowPattern.MatchString(fp):
			t.Errorf("%v: ja4 %q is not a fingerprint", r, fp)
		case (r.network == "h2" || r.network == "grpc") && fp[8:10] != "h2":
			t.Errorf("%v: ALPN part of %q should be h2", r, fp)
		}
	}
}
