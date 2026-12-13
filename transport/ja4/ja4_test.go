package ja4

import "testing"

// JA4 规范（FoxIO）给出的示例 ClientHello。
var specHello = Hello{
	Versions:         []uint16{0x0a0a, 0x0304, 0x0303},
	CipherSuites:     []uint16{0x1a1a, 0x1301, 0x1302, 0x1303, 0xc02b, 0xc02c, 0xc02f, 0xc030, 0xcca8, 0xcca9, 0xc013, 0xc014, 0x009c, 0x009d, 0x002f, 0x0035},
	Extensions:       []uint16{0x2a2a, 0x001b, 0x0000, 0x0033, 0x0010, 0x4469, 0x0017, 0x002d, 0x000d, 0x0005, 0x0023, 0x0012, 0x002b, 0xff01, 0x000b, 0x000a, 0x0015, 0xfafa},
	ALPN:             []string{"h2", "http/1.1"},
	SignatureSchemes: []uint16{0x0403, 0x0804, 0x0401, 0x0503, 0x0805, 0x0501, 0x0806, 0x0601},
}

func TestComputeSpecExample(t *testing.T) {
	if got, want := Compute(specHello), "t13d1516h2_8daaf6152771_e5627efa2ab1"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// 扩展和套件的顺序被打乱（Chrome 的随机化）不影响指纹；签名算法的顺序则会影响。
func TestComputeIgnoresCipherAndExtensionOrder(t *testing.T) {
	shuffled := specHello
	shuffled.CipherSuites = []uint16{0x0035, 0x1301, 0xc02b, 0x1302, 0x1303, 0xc02c, 0xc02f, 0xc030, 0xcca8, 0xcca9, 0xc013, 0xc014, 0x009c, 0x009d, 0x002f, 0x3a3a}
	shuffled.Extensions = []uint16{0x0015, 0x000a, 0x000b, 0xff01, 0x002b, 0x0012, 0x0023, 0x0005, 0x000d, 0x002d, 0x0017, 0x4469, 0x0010, 0x0033, 0x0000, 0x001b}
	if got, want := Compute(shuffled), Compute(specHello); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	reordered := specHello
	reordered.SignatureSchemes = []uint16{0x0804, 0x0403, 0x0401, 0x0503, 0x0805, 0x0501, 0x0806, 0x0601}
	if Compute(reordered) == Compute(specHello) {
		t.Fatal("signature algorithm order must affect the fingerprint")
	}
}

func TestComputeFirstSection(t *testing.T) {
	for _, c := range []struct {
		name string
		h    Hello
		want string
	}{
		{"empty", Hello{}, "t00i000000_000000000000_000000000000"},
		{"quic", Hello{QUIC: true, Versions: []uint16{0x0304}, CipherSuites: []uint16{0x1301}, Extensions: []uint16{0x0000, 0x0010}, ALPN: []string{"h3"}}, "q13d0102h3"},
		{"legacy tls1.2 without sni or alpn", Hello{Versions: []uint16{0x0303}, CipherSuites: []uint16{0xc02f}, Extensions: []uint16{0x000d}}, "t12i010100"},
		{"grease only version", Hello{Versions: []uint16{0x0a0a}}, "t00i000000"},
		{"tls1.1", Hello{Versions: []uint16{0x0302, 0x0301}}, "t11i000000"},
		{"ssl3", Hello{Versions: []uint16{0x0300}}, "ts3i000000"},
		{"counts capped at 99", Hello{Versions: []uint16{0x0304}, CipherSuites: make([]uint16, 120), Extensions: sequence(1, 130)}, "t13i9999"},
		{"single character alpn", Hello{ALPN: []string{"h"}}, "t00i0000hh"},
		{"non alphanumeric alpn uses hex", Hello{ALPN: []string{"\xab\xcd"}}, "t00i0000ad"},
		{"alphanumeric head only uses hex", Hello{ALPN: []string{"0\xab"}}, "t00i00003b"},
		{"alphanumeric ends", Hello{ALPN: []string{"0\xab\xcd1"}}, "t00i000001"},
		{"empty first alpn", Hello{ALPN: []string{"", "h2"}}, "t00i000000"},
	} {
		got := Compute(c.h)
		if len(got) != 36 || got[:len(c.want)] != c.want {
			t.Errorf("%s: got %s, want prefix %s", c.name, got, c.want)
		}
	}
}

func sequence(from, n int) []uint16 {
	out := make([]uint16, n)
	for i := range out {
		out[i] = uint16(from + i)
	}
	return out
}

// 没有签名算法时 c 段只哈希扩展列表，不带下划线。
func TestComputeWithoutSignatureAlgorithms(t *testing.T) {
	h := Hello{Versions: []uint16{0x0303}, CipherSuites: []uint16{0x002f}, Extensions: []uint16{0x000a, 0x0005}}
	if got, want := Compute(h), "t12i010200_"+truncatedHash("002f")+"_"+truncatedHash("0005,000a"); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestIsGREASE(t *testing.T) {
	for _, v := range []uint16{0x0a0a, 0x1a1a, 0x7a7a, 0xfafa} {
		if !isGREASE(v) {
			t.Errorf("%04x must be GREASE", v)
		}
	}
	for _, v := range []uint16{0x0000, 0x0a1a, 0x1301, 0x0a0b, 0xff01} {
		if isGREASE(v) {
			t.Errorf("%04x must not be GREASE", v)
		}
	}
}
