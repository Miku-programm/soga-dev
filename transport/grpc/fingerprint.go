package grpc

import (
	"net"

	"google.golang.org/grpc/credentials"
	"recovered.local/soga/transport/ja4"
)

// soga-dev 新增：gRPC 的 TLS 握手在凭据内部完成，流处理函数拿不到连接。
// 这里在握手后把底层连接上记下的 JA4 信息放进 AuthInfo，再由 peer 信息带到流上。
type fingerprintCredentials struct {
	credentials.TransportCredentials
}

func (c fingerprintCredentials) ServerHandshake(raw net.Conn) (net.Conn, credentials.AuthInfo, error) {
	conn, info, err := c.TransportCredentials.ServerHandshake(raw)
	if err != nil {
		return conn, info, err
	}
	if tlsInfo, ok := info.(credentials.TLSInfo); ok {
		return conn, fingerprintAuthInfo{TLSInfo: tlsInfo, record: ja4.Of(raw)}, nil
	}
	return conn, info, nil
}

func (c fingerprintCredentials) Clone() credentials.TransportCredentials {
	return fingerprintCredentials{c.TransportCredentials.Clone()}
}

// fingerprintAuthInfo 嵌入 TLSInfo，保留其全部方法（安全级别、channelz 等）。
type fingerprintAuthInfo struct {
	credentials.TLSInfo
	record *ja4.Record
}

func (i fingerprintAuthInfo) JA4Record() *ja4.Record { return i.record }
