package accesslog

import (
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	C "recovered.local/soga/config"
	"recovered.local/soga/transport/ja4"
	L "recovered.local/soga/util/logx"
)

// 本文件为 soga-dev 新增，不对应原样本中的任何函数。
//
// 每条完成了 TLS/REALITY 握手的连接产生一条 JA4 记录，不论对方是谁：
// 通过认证的带上用户 ID，认证失败或始终没有认证的用户 ID 为 0。
//   - ja4_logs_enable=true  以 INFO 级别写入程序日志；
//   - ja4_clickhouse=true   写入 ClickHouse 的 ja4_clickhouse_table 表，
//     地址、库、账号、批量大小、自动建表沿用 access_log_clickhouse_* 配置。
// 两者互相独立，也不依赖 access_log_enable。

type ja4Record struct {
	at          time.Time
	security    string
	ip          string
	port        int
	serverPort  int
	serverName  string
	fingerprint string
	user        int64
}

var ja4Queue = make(chan ja4Record, 8192)
var ja4Once sync.Once
var ja4Dropped atomic.Int64

// RecordJA4 是 transport/ja4 的事件出口，在连接处理路径上同步调用，不能阻塞。
func RecordJA4(e ja4.Event) {
	logs, clickhouse := C.JA4Settings()
	if !logs && !clickhouse {
		return
	}
	r := ja4Record{at: e.Time, security: e.Security, serverName: cleanServerName(e.ServerName), fingerprint: e.Fingerprint, user: e.UserID}
	r.ip, r.port = addressParts(e.Remote)
	_, r.serverPort = addressParts(e.Local)
	if logs {
		name := r.serverName
		if name == "" {
			name = "-"
		}
		L.V8GN5Stk(0, "ja4: %v, user: %v, remote: %v, sni: %v, port: %v, security: %v", r.fingerprint, r.user, net.JoinHostPort(r.ip, strconv.Itoa(r.port)), name, r.serverPort, r.security)
	}
	if clickhouse {
		ja4Once.Do(func() { go ja4WriterLoop() })
		select {
		case ja4Queue <- r:
		default:
			ja4Dropped.Add(1)
		}
	}
}

func addressParts(a net.Addr) (string, int) {
	switch a := a.(type) {
	case *net.TCPAddr:
		return a.IP.String(), a.Port
	case *net.UDPAddr:
		return a.IP.String(), a.Port
	case nil:
		return "", 0
	}
	host, port, err := net.SplitHostPort(a.String())
	if err != nil {
		return a.String(), 0
	}
	n, _ := strconv.Atoi(port)
	return host, n
}

// cleanServerName 限制 SNI 的长度和字符集。SNI 完全由对端控制，标准库不校验字符，
// 原样写入会让对端往日志里注入换行或控制字符。
func cleanServerName(s string) string {
	if len(s) > 255 {
		s = s[:255]
	}
	clean := true
	for i := 0; i < len(s); i++ {
		if c := s[i]; c <= 0x20 || c >= 0x7f || c == '|' || c == '"' || c == '\\' {
			clean = false
			break
		}
	}
	if clean {
		return s
	}
	b := []byte(s)
	for i, c := range b {
		if c <= 0x20 || c >= 0x7f || c == '|' || c == '"' || c == '\\' {
			b[i] = '?'
		}
	}
	return string(b)
}

// ja4Writer 把记录攒成批写入 ClickHouse。失败的批次直接丢弃，与访问日志的做法一致。
type ja4Writer struct {
	config   *C.ZNxaPWNlDqa
	transfer *aGuDZ8NsNT // 只借用它带账号头的 POST 实现
	insert   string
	rows     strings.Builder
	count    int
	ready    bool
	lastInit time.Time
}

func newJA4Writer(config *C.ZNxaPWNlDqa) *ja4Writer {
	w := &ja4Writer{config: config, ready: !config.EVFQh90cvJK}
	w.transfer = &aGuDZ8NsNT{jVe51FV: config, yw1h7z1aNajs: &http.Client{Timeout: 10 * time.Second}}
	if config.ASvYULtJ7 != "" {
		query := "INSERT INTO " + config.FullTable() + " (time, node_id, user_id, security, ip, port, server_port, sni, ja4) FORMAT JSONEachRow"
		w.insert = config.ASvYULtJ7 + "/?query=" + url.QueryEscape(query)
	} else {
		L.V8GN5Stk(8, "access_log_clickhouse_addr is empty, ja4 records will be dropped")
	}
	return w
}

func (w *ja4Writer) createTable() string {
	return "CREATE TABLE IF NOT EXISTS " + w.config.FullTable() + ` (
	time DateTime,
	node_id String,
	user_id Int64,
	security LowCardinality(String),
	ip String,
	port UInt16,
	server_port UInt16,
	sni String,
	ja4 String
) ENGINE = MergeTree PARTITION BY toYYYYMMDD(time) ORDER BY (time, ja4)`
}

func (w *ja4Writer) add(r *ja4Record, node string) {
	if w.insert == "" {
		return
	}
	b := &w.rows
	b.WriteString(`{"time":`)
	b.WriteString(strconv.FormatInt(r.at.Unix(), 10))
	b.WriteString(`,"node_id":`)
	oRjSReB(b, node)
	b.WriteString(`,"user_id":`)
	b.WriteString(strconv.FormatInt(r.user, 10))
	b.WriteString(`,"security":`)
	oRjSReB(b, r.security)
	b.WriteString(`,"ip":`)
	oRjSReB(b, r.ip)
	b.WriteString(`,"port":`)
	b.WriteString(strconv.Itoa(r.port))
	b.WriteString(`,"server_port":`)
	b.WriteString(strconv.Itoa(r.serverPort))
	b.WriteString(`,"sni":`)
	oRjSReB(b, r.serverName)
	b.WriteString(`,"ja4":`)
	oRjSReB(b, r.fingerprint)
	b.WriteString("}\n")
	w.count++
	if w.count >= w.config.BaLySDum3K {
		w.flush()
	}
}

func (w *ja4Writer) flush() {
	if w.count == 0 {
		return
	}
	n := w.count
	if w.init() {
		if err := w.transfer.kByXwtYgYQ(w.insert, []byte(w.rows.String())); err != nil {
			L.V8GN5Stk(4, "write %v ja4 records to clickhouse failed: %v", n, err)
		}
	}
	w.rows.Reset()
	w.count = 0
}

// init 在 access_log_clickhouse_auto_create 打开时建库建表；失败后至少间隔一分钟再试。
func (w *ja4Writer) init() bool {
	if w.ready {
		return true
	}
	now := time.Now()
	if !w.lastInit.IsZero() && now.Sub(w.lastInit) < time.Minute {
		return false
	}
	w.lastInit = now
	if err := w.transfer.kByXwtYgYQ(w.config.ASvYULtJ7+"/", []byte("CREATE DATABASE IF NOT EXISTS `"+w.config.ZH4VO_H4JZ+"`")); err != nil {
		L.V8GN5Stk(4, "create clickhouse database <%v> failed: %v", w.config.ZH4VO_H4JZ, err)
		return false
	}
	if err := w.transfer.kByXwtYgYQ(w.config.ASvYULtJ7+"/", []byte(w.createTable())); err != nil {
		L.V8GN5Stk(4, "create clickhouse table <%v> failed: %v", w.config.FullTable(), err)
		return false
	}
	w.ready = true
	return true
}

func (w *ja4Writer) close() {
	w.flush()
	w.transfer.yw1h7z1aNajs.CloseIdleConnections()
}

// ja4WriterLoop 每秒刷新一次。配置在重载后可能变化，所以每次刷新前比对，变了就按新配置重建。
func ja4WriterLoop() {
	defer func() {
		if p := recover(); p != nil {
			L.V8GN5Stk(8, "ja4 clickhouse writer panic: %v", p)
		}
	}()
	writer := newJA4Writer(C.JA4ClickHouseConfiguration())
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case r := <-ja4Queue:
			writer.add(&r, C.NodeIDText())
		case <-ticker.C:
			writer.flush()
			if current := C.JA4ClickHouseConfiguration(); *current != *writer.config {
				writer.close()
				writer = newJA4Writer(current)
			}
			if n := ja4Dropped.Swap(0); n > 0 {
				L.V8GN5Stk(4, "ja4 queue full, dropped %v records", n)
			}
		}
	}
}
