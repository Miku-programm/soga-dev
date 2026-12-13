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

type ja4Row struct {
	Time       int64  `json:"time"`
	NodeID     string `json:"node_id"`
	UserID     int64  `json:"user_id"`
	Security   string `json:"security"`
	IP         string `json:"ip"`
	Port       int    `json:"port"`
	ServerPort int    `json:"server_port"`
	SNI        string `json:"sni"`
	JA4        string `json:"ja4"`
}

var ja4RowPattern = regexp.MustCompile(`^t1[23]d\d{4}[0-9a-z]{2}_[0-9a-f]{12}_[0-9a-f]{12}$`)

// ja4Fixture 起一个本地假 ClickHouse，并加载开启了 ja4_logs_enable 与 ja4_clickhouse 的配置。
// 返回的函数等到至少 n 行后返回目前收到的全部行。
func ja4Fixture(t *testing.T) func(n int) []ja4Row {
	t.Helper()
	var mu sync.Mutex
	var lines []string
	clickhouse := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Query().Get("query") != "" {
			mu.Lock()
			lines = append(lines, strings.Split(strings.TrimRight(string(body), "\n"), "\n")...)
			mu.Unlock()
		}
	}))
	t.Cleanup(clickhouse.Close)
	path := filepath.Join(t.TempDir(), "soga.conf")
	conf := "listen=127.0.0.1\ndy_limit_enable=false\naccess_log_enable=false\nlog_file=false\nban_private_ip=false\nforbidden_bit_torrent=false\ntcp_timeout=1\nudp_timeout=1\n" +
		"node_id=32\nja4_logs_enable=true\nja4_clickhouse=true\naccess_log_clickhouse_addr=" + clickhouse.URL + "\n"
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
	return func(n int) []ja4Row {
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
		t.Logf("clickhouse rows:\n%s", strings.Join(got, "\n"))
		rows := make([]ja4Row, len(got))
		for i, line := range got {
			if err := json.Unmarshal([]byte(line), &rows[i]); err != nil {
				t.Fatalf("%v: %s", err, line)
			}
			if rows[i].Time == 0 || rows[i].NodeID != "32" || rows[i].IP != "127.0.0.1" || rows[i].Port == 0 || !ja4RowPattern.MatchString(rows[i].JA4) {
				t.Fatalf("unexpected row %s", line)
			}
		}
		return rows
	}
}

// REALITY 的三种结果各记一条：通过 REALITY 认证且 VLESS 认证成功的带用户；
// 通过 REALITY 认证但 VLESS 认证失败的、以及根本不是 REALITY 客户端而被转发到伪装站的，user_id 都为 0。
func TestJA4RealityRecords(t *testing.T) {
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
	serverPort := v.kX5i8U[0].Addr().(*net.TCPAddr).Port

	// 1. REALITY 认证通过，VLESS 认证成功。
	targetPort, done := trojanMatrixTarget(t, false)
	wire, want := vlessMatrixWire(false, targetPort)
	c := nativeRealityClient(t, addr, key)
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

	// 2. REALITY 认证通过，但 VLESS 用户不存在。
	c = nativeRealityClient(t, addr, key)
	c.Write(make([]byte, 17))
	c.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	c.Read(make([]byte, 1))
	c.Close()

	// 3. 普通 TLS 客户端（不是 REALITY 客户端）：被转发到伪装站，握手对的是伪装站的证书。
	plain, err := tls.DialWithDialer(&net.Dialer{Timeout: 2 * time.Second}, "tcp", addr, &tls.Config{ServerName: "hysteria", InsecureSkipVerify: true, MinVersion: tls.VersionTLS13})
	if err != nil {
		t.Fatal(err)
	}
	plain.Close()

	all := rows(3)
	if len(all) != 3 {
		t.Fatalf("%d rows, want 3", len(all))
	}
	var chrome string
	users := map[int64]int{}
	forwarded := 0
	for _, row := range all {
		if row.Security != "reality" || row.ServerPort != serverPort || row.SNI != "hysteria" {
			t.Fatalf("unexpected row %+v", row)
		}
		users[row.UserID]++
		if row.UserID == 9 {
			chrome = row.JA4
		}
	}
	if users[9] != 1 || users[0] != 2 || chrome == "" {
		t.Fatalf("users %v", users)
	}
	// 测试客户端用 uTLS 模拟 Chrome：15 个套件、ALPN 为 h2，套件哈希是 Chrome 广为人知的 8daaf6152771。
	if !strings.HasPrefix(chrome, "t13d15") || chrome[8:10] != "h2" || !strings.Contains(chrome, "_8daaf6152771_") {
		t.Errorf("authenticated client fingerprint %q does not look like Chrome", chrome)
	}
	for _, row := range all {
		if row.UserID == 0 && row.JA4 != chrome {
			forwarded++ // Go 标准库客户端，指纹与 Chrome 不同
		}
	}
	if forwarded != 1 {
		t.Errorf("want exactly one non-REALITY client row, got %d", forwarded)
	}
}

// 开启 ja4_clickhouse 后，五种监听装配下每条 TLS 连接都要有一条 JA4 记录：
// 通过认证的带上用户 ID，认证失败的探测 user_id 为 0，明文连接没有记录。
// 客户端沿用传输矩阵测试的独立实现（Go 标准库 TLS），ClickHouse 用本地假服务端代替。
func TestJA4RecordPerConnectionWithUser(t *testing.T) {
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
	ports := map[int]run{}
	probePort := 0
	for _, r := range runs {
		t.Run(fmt.Sprintf("%s/tls=%t", r.network, r.encrypted), func(t *testing.T) {
			probe, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			port := probe.Addr().(*net.TCPAddr).Port
			addr := probe.Addr().String()
			probe.Close()
			ports[port] = r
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
				// 先模拟一次探测：TLS 握手成功但 VLESS 认证失败。服务端要按未认证记录它并继续正常服务。
				probePort = port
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

	const wantRows = 6 // 五条认证成功的 TLS 连接 + 一条认证失败的探测；明文连接没有记录
	got := rows(wantRows)
	if len(got) != wantRows {
		t.Fatalf("%d rows, want %d", len(got), wantRows)
	}
	authenticated := map[string]int{}
	probes := 0
	for _, row := range got {
		r, known := ports[row.ServerPort]
		if !known || !r.encrypted || row.Security != "tls" || row.SNI != "hysteria" {
			t.Fatalf("unexpected row %+v", row)
		}
		switch row.UserID {
		case 9:
			authenticated[r.network]++
			if (r.network == "h2" || r.network == "grpc") && row.JA4[8:10] != "h2" {
				t.Errorf("%s: ALPN part of %q should be h2", r.network, row.JA4)
			}
		case 0:
			probes++
			if row.ServerPort != probePort {
				t.Errorf("unauthenticated row on unexpected listener: %+v", row)
			}
		default:
			t.Fatalf("unexpected user in %+v", row)
		}
	}
	if probes != 1 || len(authenticated) != 5 {
		t.Fatalf("probes=%d authenticated=%v", probes, authenticated)
	}
	for network, n := range authenticated {
		if n != 1 {
			t.Fatalf("%s has %d authenticated rows", network, n)
		}
	}
}
