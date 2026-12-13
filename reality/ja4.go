package reality

import "recovered.local/soga/transport/ja4"

// soga-dev 新增，不对应原样本或上游 REALITY 的任何函数。

// clientHelloJA4 由已解析的 ClientHello 计算 JA4 指纹。
func clientHelloJA4(hello *clientHelloMsg) string {
	versions := hello.supportedVersions
	if len(versions) == 0 {
		versions = []uint16{hello.vers}
	}
	signatures := make([]uint16, len(hello.supportedSignatureAlgorithms))
	for i, v := range hello.supportedSignatureAlgorithms {
		signatures[i] = uint16(v)
	}
	return ja4.Compute(ja4.Hello{
		Versions:         versions,
		CipherSuites:     hello.cipherSuites,
		Extensions:       hello.extensions,
		ALPN:             hello.alpnProtocols,
		SignatureSchemes: signatures,
	})
}

// JA4Pending 返回握手时登记的 JA4 记录；未开启时为 nil。
func (c *Conn) JA4Pending() *ja4.Pending { return c.pending }
