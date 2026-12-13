package accesslog

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	C "recovered.local/soga/config"
	"recovered.local/soga/transport/ja4"
)

const sampleJA4 = "t13d1516h2_8daaf6152771_e5627efa2ab1"

type fakeClickHouse struct {
	mu       sync.Mutex
	commands []string // 不带 query 参数的请求体：建库、建表
	queries  []string // INSERT 的 query 参数
	rows     []string
}

func (f *fakeClickHouse) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	if q := r.URL.Query().Get("query"); q != "" {
		f.queries = append(f.queries, q)
		f.rows = append(f.rows, strings.Split(strings.TrimRight(string(body), "\n"), "\n")...)
	} else {
		f.commands = append(f.commands, string(body))
	}
}

func (f *fakeClickHouse) snapshot() (commands, queries, rows []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.commands...), append([]string(nil), f.queries...), append([]string(nil), f.rows...)
}

// ja4_clickhouse 打开时，认证用户和未认证连接的记录都写入 ClickHouse 的 JA4 表；
// 它不依赖 access_log_enable，连接参数沿用 access_log_clickhouse_*。
func TestRecordJA4WritesToClickHouse(t *testing.T) {
	oldPath := C.ConfigurationPath()
	defer C.MkwNWciPHS(oldPath)
	fake := &fakeClickHouse{}
	server := httptest.NewServer(fake)
	defer server.Close()
	loadAccessFixture(t, t.TempDir(), false, "node_id=12\nja4_logs_enable=true\nja4_clickhouse=true\nja4_clickhouse_table=fingerprints\naccess_log_clickhouse_database=db\naccess_log_clickhouse_addr="+server.URL+"\n")

	at := time.Unix(1700000000, 0)
	remote := &net.TCPAddr{IP: net.ParseIP("1.2.3.4"), Port: 51234}
	local := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 443}
	RecordJA4(ja4.Event{Time: at, Security: "tls", Remote: remote, Local: local, ServerName: "example.com", Fingerprint: sampleJA4, UserID: 1001})
	RecordJA4(ja4.Event{Time: at, Security: "reality", Remote: remote, Local: local, ServerName: "evil\"\n|name\x01", Fingerprint: sampleJA4})

	var commands, queries, rows []string
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if commands, queries, rows = fake.snapshot(); len(rows) >= 2 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if len(rows) != 2 {
		t.Fatalf("rows %q commands %q", rows, commands)
	}
	if len(commands) != 2 || commands[0] != "CREATE DATABASE IF NOT EXISTS `db`" || !strings.HasPrefix(commands[1], "CREATE TABLE IF NOT EXISTS `db`.`fingerprints` (") || !strings.Contains(commands[1], "user_id Int64") || !strings.Contains(commands[1], "ja4 String") {
		t.Fatalf("commands %q", commands)
	}
	if len(queries) == 0 || queries[0] != "INSERT INTO `db`.`fingerprints` (time, node_id, user_id, security, ip, port, server_port, sni, ja4) FORMAT JSONEachRow" {
		t.Fatalf("queries %q", queries)
	}
	want := []string{
		`{"time":1700000000,"node_id":"12","user_id":1001,"security":"tls","ip":"1.2.3.4","port":51234,"server_port":443,"sni":"example.com","ja4":"` + sampleJA4 + `"}`,
		`{"time":1700000000,"node_id":"12","user_id":0,"security":"reality","ip":"1.2.3.4","port":51234,"server_port":443,"sni":"evil???name?","ja4":"` + sampleJA4 + `"}`,
	}
	if rows[0] != want[0] || rows[1] != want[1] {
		t.Fatalf("rows\n%s\n%s", rows[0], rows[1])
	}
}

// 两个开关都关闭时不做任何事，也不启动写入协程。
func TestRecordJA4Disabled(t *testing.T) {
	oldPath := C.ConfigurationPath()
	defer C.MkwNWciPHS(oldPath)
	loadAccessFixture(t, t.TempDir(), false, "")
	before := len(ja4Queue)
	RecordJA4(ja4.Event{Time: time.Now(), Fingerprint: sampleJA4})
	if len(ja4Queue) != before {
		t.Fatal("record queued while disabled")
	}
}

func TestCleanServerNameAndAddressParts(t *testing.T) {
	if got := cleanServerName("www.example.com"); got != "www.example.com" {
		t.Fatal(got)
	}
	if got := cleanServerName(strings.Repeat("a", 300)); len(got) != 255 {
		t.Fatal(len(got))
	}
	if got := cleanServerName("a b\r\n\x7f\xffc"); got != "a?b????c" {
		t.Fatalf("%q", got)
	}
	if ip, port := addressParts(&net.UDPAddr{IP: net.ParseIP("::1"), Port: 53}); ip != "::1" || port != 53 {
		t.Fatal(ip, port)
	}
	if ip, port := addressParts(nil); ip != "" || port != 0 {
		t.Fatal(ip, port)
	}
}
