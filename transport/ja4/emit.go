package ja4

import (
	"net"
	"sync/atomic"
	"time"
)

// Event 是一条连接的 JA4 记录。每条读到了 ClientHello 的连接恰好产生一条：
// 通过代理协议认证的带上用户 ID，认证失败或始终没有认证的 UserID 为 0。
type Event struct {
	Time        time.Time // 握手时间
	Security    string    // "tls" 或 "reality"
	Remote      net.Addr
	Local       net.Addr
	ServerName  string
	Fingerprint string
	UserID      int64
}

var sink atomic.Pointer[func(Event)]

// SetSink 设置事件出口；nil 表示关闭记录。创建监听时由 transport/listener 按配置同步。
func SetSink(f func(Event)) {
	if f == nil {
		sink.Store(nil)
		return
	}
	sink.Store(&f)
}

// Enabled 报告当前是否有事件出口。
func Enabled() bool { return sink.Load() != nil }

// Emit 把事件交给出口；未开启时什么都不做。
func Emit(e Event) {
	if f := sink.Load(); f != nil {
		(*f)(e)
	}
}

// 握手后这么久仍没有任何一层认领（认证成功或失败）的连接，按"未认证"记录。
// 取值略大于各协议读取认证数据的最长期限（120 秒）。
var unclaimedTimeout = 130 * time.Second

// Pending 是握手时生成、等待认证结果的记录。握手那一刻还不知道对方是谁，
// 所以先挂在连接上：协议层认证出用户后调用 Report 补上用户并写出；
// 认证失败时以 0 调用；始终没人认领的由定时器兜底写出。只会写出一次。
type Pending struct {
	event Event
	done  atomic.Bool
	timer *time.Timer
}

// NewPending 登记一条待认领的记录。
func NewPending(e Event) *Pending {
	p := &Pending{event: e}
	p.timer = time.AfterFunc(unclaimedTimeout, func() { p.Report(0) })
	return p
}

// Report 写出记录，user 为 0 表示未认证。对 nil 和重复调用都是空操作。
func (p *Pending) Report(user int64) {
	if p == nil || !p.done.CompareAndSwap(false, true) {
		return
	}
	p.timer.Stop()
	e := p.event
	e.UserID = user
	Emit(e)
}

// Fingerprint 返回该连接的 JA4 指纹。
func (p *Pending) Fingerprint() string {
	if p == nil {
		return ""
	}
	return p.event.Fingerprint
}
