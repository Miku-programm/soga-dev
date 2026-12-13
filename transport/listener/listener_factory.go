package listener

import (
	"crypto/tls"
	"fmt"
	"net"
	H2 "recovered.local/soga/transport/h2"
	G "recovered.local/soga/net/relay"
	P "recovered.local/soga/transport/proxyproto"
	GRPC "recovered.local/soga/transport/grpc"
	X "recovered.local/soga/transport/xhttp"
	T "recovered.local/soga/transport/encmux"
	"recovered.local/soga/reality"
	"recovered.local/soga/accesslog"
	C "recovered.local/soga/config"
	"recovered.local/soga/transport/ja4"
)

// NewListener @0x18b9340 preserves original wrapper order and cleanup. The
// defer at 0x18c2800 reads the local setup error, not the returned error: the
// explicit invalid-network/Reality branches therefore do not close the raw
// listener. This original distinction is intentionally retained.
func (o *Ap9uD2) NewListener() (net.Listener, error) {
	listener, setupError := G.D9_HjRw(&net.TCPAddr{IP: net.ParseIP(o.Host), Port: o.Port})
	if setupError != nil {
		return nil, setupError
	}
	defer func() {
		if setupError != nil {
			_ = listener.Close()
		}
	}()
	if o.ProxyProtocol {
		p := &P.KprDQw4aZEOg{I9Hb4SAu: listener}
		if o.ForceProxyProtocol {
			p.Uw20KUu1 = func(net.Addr) (P.XTAkygU, error) { return 3, nil }
		} //0x18c4080
		listener = p
	}
	if o.Tunnel != nil {
		var wrapped net.Listener
		wrapped, setupError = T.HNbZee047(listener, o.Tunnel)
		if setupError != nil {
			return nil, setupError
		}
		listener = wrapped
	}
	if o.Network == "" {
		o.Network = "tcp"
	}
	// soga-dev 新增：ja4_logs_enable 或 ja4_clickhouse 打开时，为每条连接记录客户端的 JA4 指纹。
	// 握手回调里先登记，协议层认证出用户后再补上用户写出；都关闭时走原路径。
	logs, clickhouse := C.JA4Settings()
	fingerprint := logs || clickhouse
	newTLSListener := tls.NewListener
	if fingerprint {
		ja4.SetSink(accesslog.RecordJA4)
		newTLSListener = ja4.NewTLSListener
		if o.TLS != nil {
			ja4.Instrument(o.TLS)
		}
	} else {
		ja4.SetSink(nil)
	}
	switch o.Network {
	case "tcp", "xhttp":
		if o.TLS != nil {
			listener = newTLSListener(listener, o.TLS)
		} else if o.Reality != nil {
			listener = reality.NewListener(listener, o.Reality)
		}
	case "ws":
		if o.TLS != nil {
			listener = newTLSListener(listener, o.TLS)
		} else if o.Reality != nil {
			return nil, fmt.Errorf("reality not support websocket")
		}
	case "h2", "grpc":
		if o.Reality != nil {
			return nil, fmt.Errorf("reality not support h2 or grpc")
		}
		// 这两种传输的 TLS 由 http.Server / gRPC 凭据在内部建立，只能给底层连接附带记录槽。
		if fingerprint && o.TLS != nil {
			listener = ja4.WrapListener(listener)
		}
	default:
		return nil, fmt.Errorf("unknown stream type: <%v>", o.Network)
	}
	switch o.Network {
	case "h2":
		listener = H2.Qi8msD8m74(listener, o.Path, o.TLS)
	case "ws":
		listener = H7N2ayu(listener, o.Path)
	case "grpc":
		listener = GRPC.SNiVo8(listener, o.ServiceName, o.TLS)
	case "xhttp":
		listener = X.DWB3oG(listener, o.XHTTP)
	}
	return listener, nil
}
