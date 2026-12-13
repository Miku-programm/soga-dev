package reality

import "testing"

// 与 transport/ja4 的规范样例一致：REALITY 自己解析出的 ClientHello 字段要算出同一个指纹。
func TestClientHelloJA4(t *testing.T) {
	hello := &clientHelloMsg{
		vers:                         VersionTLS12,
		supportedVersions:            []uint16{0x0a0a, VersionTLS13, VersionTLS12},
		cipherSuites:                 []uint16{0x1a1a, 0x1301, 0x1302, 0x1303, 0xc02b, 0xc02c, 0xc02f, 0xc030, 0xcca8, 0xcca9, 0xc013, 0xc014, 0x009c, 0x009d, 0x002f, 0x0035},
		extensions:                   []uint16{0x2a2a, 0x001b, 0x0000, 0x0033, 0x0010, 0x4469, 0x0017, 0x002d, 0x000d, 0x0005, 0x0023, 0x0012, 0x002b, 0xff01, 0x000b, 0x000a, 0x0015},
		alpnProtocols:                []string{"h2", "http/1.1"},
		supportedSignatureAlgorithms: []SignatureScheme{0x0403, 0x0804, 0x0401, 0x0503, 0x0805, 0x0501, 0x0806, 0x0601},
	}
	if got, want := clientHelloJA4(hello), "t13d1516h2_8daaf6152771_e5627efa2ab1"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	// 没有 supported_versions 扩展时用 ClientHello 的 legacy 版本。
	hello.supportedVersions = nil
	if got := clientHelloJA4(hello); got[:3] != "t12" {
		t.Fatalf("legacy version: %s", got)
	}
}
