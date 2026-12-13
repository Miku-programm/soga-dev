package inbound

import (
	"net"
	"strconv"

	C "recovered.local/soga/config"
	J "recovered.local/soga/net/sess"
	"recovered.local/soga/transport/ja4"
	Log "recovered.local/soga/util/logx"
)

// soga-dev 新增（ja4_logs_enable / ja4_clickhouse），不对应原样本中的任何函数。
// 只记录通过认证的用户；认证失败的连接不调用这里，也就不产生任何记录。

// userFingerprint 在用户通过认证后调用，返回 conn 所在 TLS/REALITY 连接握手时记下的 JA4 指纹。
// ja4_logs_enable 打开时顺带写一行程序日志，每条连接只写一次（多路复用的连接会多次认证）。
// 必须在读到客户端数据之后调用（握手是惰性的）；未开启或没有 TLS 握手时返回空串。
func userFingerprint(conn net.Conn, user int64) string {
	if !ja4.Enabled() {
		return ""
	}
	record := ja4.Of(conn)
	if record == nil {
		return ""
	}
	if logs, _ := C.JA4Settings(); logs && record.FirstUse() {
		name := record.ServerName
		if name == "" {
			name = "-"
		}
		Log.V8GN5Stk(0, "ja4: %v, user: %v, remote: %v, sni: %v, port: %v, security: %v", record.Fingerprint, user, addressText(record.Remote), name, addressPort(record.Local), record.Security)
	}
	return record.Fingerprint
}

// withFingerprint 给新建的会话带上指纹，之后随访问日志写出。
func withFingerprint(session *J.ZzkV7_5l, fingerprint string) *J.ZzkV7_5l {
	session.JA4 = fingerprint
	return session
}

func addressText(a net.Addr) string {
	if a == nil {
		return "-"
	}
	return a.String()
}

func addressPort(a net.Addr) string {
	switch a := a.(type) {
	case *net.TCPAddr:
		return strconv.Itoa(a.Port)
	case *net.UDPAddr:
		return strconv.Itoa(a.Port)
	}
	return "-"
}
