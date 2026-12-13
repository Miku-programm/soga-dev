package ja4

import (
	"net"
	"sync/atomic"
	"time"
)

// 进程级开关：ja4_logs_enable 或 ja4_clickhouse 任一打开即为 true。
// 创建监听时由 transport/listener 按配置同步。
var enabled atomic.Bool

func SetEnabled(v bool) { enabled.Store(v) }
func Enabled() bool     { return enabled.Load() }

// Record 是握手时为一条连接记下的客户端信息。握手那一刻还不知道对方是谁，
// 所以只挂在连接上：协议层认证出用户后取用，没通过认证的连接不会用到它，也不产生任何记录。
type Record struct {
	Time        time.Time // 握手时间
	Security    string    // "tls" 或 "reality"
	Remote      net.Addr
	Local       net.Addr
	ServerName  string // 已经过 CleanServerName
	Fingerprint string

	used atomic.Bool
}

// FirstUse 只在第一次调用时返回 true，用来保证每条连接只写一行程序日志
// （多路复用的连接上会有多次认证）。
func (r *Record) FirstUse() bool {
	return r != nil && r.used.CompareAndSwap(false, true)
}

// CleanServerName 限制 SNI 的长度和字符集。SNI 完全由对端控制，标准库不校验字符，
// 原样写入会让对端往日志里注入换行或控制字符。
func CleanServerName(s string) string {
	if len(s) > 255 {
		s = s[:255]
	}
	bad := func(c byte) bool { return c <= 0x20 || c >= 0x7f || c == '|' || c == '"' || c == '\\' }
	clean := true
	for i := 0; i < len(s); i++ {
		if bad(s[i]) {
			clean = false
			break
		}
	}
	if clean {
		return s
	}
	b := []byte(s)
	for i, c := range b {
		if bad(c) {
			b[i] = '?'
		}
	}
	return string(b)
}
