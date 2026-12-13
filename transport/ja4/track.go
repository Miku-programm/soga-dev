package ja4

import (
	"context"
	"crypto/tls"
	"net"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"weak"
)

type slot = atomic.Pointer[Pending]

// Conn 给底层连接附带一个记录槽。只用于 TLS 由 http.Server.ServeTLS 或 gRPC 凭据
// 在内部建立的传输（h2、grpc）：那里拿不到 *tls.Conn，只能在握手回调里按底层连接回填。
type Conn struct {
	net.Conn
	pending slot
}

// JA4Pending 返回握手时登记的记录；握手尚未读到 ClientHello 时为 nil。
func (c *Conn) JA4Pending() *Pending { return c.pending.Load() }

type wrappedListener struct{ net.Listener }

func (l wrappedListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return &Conn{Conn: c}, nil
}

// WrapListener 让监听返回带记录槽的连接，配合 Instrument 过的 TLS 配置使用。
func WrapListener(l net.Listener) net.Listener { return wrappedListener{l} }

// tracked 记录由 NewTLSListener 接受的底层连接。这条路径不包装底层连接，返回的也是
// 真正的 *tls.Conn：REALITY/Vision 等代码会对连接做类型断言并直接操作底层 TCP 连接。
var tracked sync.Map // net.Conn（底层连接）-> *slot

// 只把指针类型的连接当作 map 键，避免对不可比较的动态类型取哈希时 panic。
func trackable(c net.Conn) bool {
	return c != nil && reflect.TypeOf(c).Kind() == reflect.Pointer
}

func trackedPending(c net.Conn) (*Pending, bool) {
	if !trackable(c) {
		return nil, false
	}
	if v, ok := tracked.Load(c); ok {
		return v.(*slot).Load(), true
	}
	return nil, false
}

type tlsListener struct {
	net.Listener
	config *tls.Config
}

func (l *tlsListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	conn := tls.Server(c, l.config)
	if trackable(c) {
		tracked.Store(c, new(slot))
		// *tls.Conn 被回收后再清理登记，不依赖任何一层记得调用 Close。
		runtime.AddCleanup(conn, func(raw net.Conn) { tracked.Delete(raw) }, c)
	}
	return conn, nil
}

// NewTLSListener 等价于 tls.NewListener，另外登记每条连接，使握手回调生成的记录
// 之后能从连接上找回来补用户。config 必须先经过 Instrument。
func NewTLSListener(inner net.Listener, config *tls.Config) net.Listener {
	return &tlsListener{Listener: inner, config: config}
}

var instrumented sync.Map // weak.Pointer[tls.Config] -> struct{}

// Instrument 在 config 上挂 GetConfigForClient 回调：每次握手读到 ClientHello 时登记一条
// 待认领的记录，原有回调照常调用，握手本身不受影响。回调会随 tls.Config.Clone 一起被复制，
// 所以对 http.Server.ServeTLS、gRPC 凭据这类内部克隆配置的用法同样有效。
// 同一个 config 被多个监听共用时只挂一次；必须在 config 交给任何监听之前调用。
func Instrument(config *tls.Config) {
	key := weak.Make(config)
	if _, loaded := instrumented.LoadOrStore(key, struct{}{}); loaded {
		return
	}
	runtime.AddCleanup(config, func(k weak.Pointer[tls.Config]) { instrumented.Delete(k) }, key)
	next := config.GetConfigForClient
	config.GetConfigForClient = func(info *tls.ClientHelloInfo) (*tls.Config, error) {
		if Enabled() && info.Conn != nil {
			attach(info.Conn, NewPending(Event{
				Time:        time.Now(),
				Security:    "tls",
				Remote:      info.Conn.RemoteAddr(),
				Local:       info.Conn.LocalAddr(),
				ServerName:  info.ServerName,
				Fingerprint: FromClientHello(info),
			}))
		}
		if next != nil {
			return next(info)
		}
		return nil, nil
	}
}

// attach 把记录挂到连接上。挂不上（连接不是由本包的监听接受的）也没关系：
// 记录自带的定时器到期后会按"未认证"写出，只是带不上用户。
func attach(conn net.Conn, p *Pending) {
	if c, ok := conn.(*Conn); ok {
		c.pending.Store(p)
		return
	}
	if !trackable(conn) {
		return
	}
	if v, ok := tracked.Load(conn); ok {
		v.(*slot).Store(p)
	}
}

// Of 沿着连接的包装链向下找握手时登记的记录，找不到返回 nil（对 nil 调用 Report 是空操作）。
// 支持自带 JA4Pending() 的连接（*Conn、REALITY、各 HTTP 类传输的连接）、
// 标准库和 REALITY 的 NetConn()，以及仓库内各包装类型的 GetRawConn()。
func Of(c net.Conn) *Pending {
	for depth := 0; c != nil && depth < 12; depth++ {
		if f, ok := c.(interface{ JA4Pending() *Pending }); ok {
			return f.JA4Pending()
		}
		if p, ok := trackedPending(c); ok {
			return p
		}
		switch u := c.(type) {
		case interface{ NetConn() net.Conn }:
			c = u.NetConn()
		case interface{ GetRawConn() net.Conn }:
			c = u.GetRawConn()
		default:
			return nil
		}
	}
	return nil
}

type contextKey struct{}

// ConnContext 用作 http.Server.ConnContext，把连接放进请求上下文。
func ConnContext(ctx context.Context, c net.Conn) context.Context {
	return context.WithValue(ctx, contextKey{}, c)
}

// FromContext 返回处理该请求的连接上登记的记录。
func FromContext(ctx context.Context) *Pending {
	c, _ := ctx.Value(contextKey{}).(net.Conn)
	return Of(c)
}
