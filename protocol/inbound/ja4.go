package inbound

import (
	"net"

	"recovered.local/soga/transport/ja4"
)

// soga-dev 新增（ja4_logs_enable / ja4_clickhouse），不对应原样本中的任何函数。

// reportFingerprint 给 conn 所在 TLS/REALITY 连接握手时登记的 JA4 记录补上用户并写出。
// user 为 0 表示认证失败。必须在读到客户端数据之后调用（握手是惰性的）。
// 每条连接只写出一次：多路复用的连接由第一次认证结果决定。
func reportFingerprint(conn net.Conn, user int64) {
	if !ja4.Enabled() {
		return
	}
	ja4.Of(conn).Report(user)
}
