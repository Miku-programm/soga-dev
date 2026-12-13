// Package ja4 计算 TLS ClientHello 的 JA4 指纹，并把指纹和连接关联起来。
//
// 这是 soga-dev 新增的功能包，不对应原样本中的任何函数。
// 指纹格式见 FoxIO 的 JA4 规范，例如 t13d1516h2_8daaf6152771_e5627efa2ab1：
//
//	a 段：协议(t=TCP,q=QUIC) + TLS 版本 + SNI(d=有,i=无) + 套件数 + 扩展数 + 首个 ALPN 的首尾字符
//	b 段：密码套件排序后 SHA-256 的前 12 位
//	c 段：扩展排序（去掉 SNI、ALPN）加签名算法（原顺序）SHA-256 的前 12 位
//
// GREASE 值在计数和哈希中都被忽略。
package ja4

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"sort"
	"strings"
)

// Hello 是计算 JA4 所需的 ClientHello 字段，全部按报文中的原始顺序给出。
type Hello struct {
	QUIC bool
	// Versions 是 supported_versions 扩展的内容；没有该扩展时放入 ClientHello 的 legacy 版本。
	Versions         []uint16
	CipherSuites     []uint16
	Extensions       []uint16
	ALPN             []string
	SignatureSchemes []uint16
}

const (
	extensionServerName = 0x0000
	extensionALPN       = 0x0010
	emptyHash           = "000000000000"
)

// isGREASE 判断 RFC 8701 的保留值：0x0a0a、0x1a1a … 0xfafa。
func isGREASE(v uint16) bool {
	return v&0x0f0f == 0x0a0a && v>>8 == v&0xff
}

func versionCode(versions []uint16) string {
	var highest uint16
	for _, v := range versions {
		if !isGREASE(v) && v > highest {
			highest = v
		}
	}
	switch highest {
	case 0x0304:
		return "13"
	case 0x0303:
		return "12"
	case 0x0302:
		return "11"
	case 0x0301:
		return "10"
	case 0x0300:
		return "s3"
	case 0x0002:
		return "s2"
	}
	return "00"
}

func isAlphanumeric(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z'
}

// alpnCode 取首个 ALPN 值的首尾字符；首尾不是字母数字时改用整个值十六进制表示的首尾字符。
func alpnCode(protocols []string) string {
	if len(protocols) == 0 || protocols[0] == "" {
		return "00"
	}
	first := protocols[0]
	head, tail := first[0], first[len(first)-1]
	if isAlphanumeric(head) && isAlphanumeric(tail) {
		return string([]byte{head, tail})
	}
	encoded := hex.EncodeToString([]byte(first))
	return string([]byte{encoded[0], encoded[len(encoded)-1]})
}

func twoDigits(n int) string {
	if n > 99 {
		n = 99
	}
	return string([]byte{byte('0' + n/10), byte('0' + n%10)})
}

func hexList(values []uint16, sorted bool) string {
	if sorted {
		values = append([]uint16(nil), values...)
		sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	}
	var b strings.Builder
	b.Grow(len(values) * 5)
	const digits = "0123456789abcdef"
	for i, v := range values {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte(digits[v>>12])
		b.WriteByte(digits[v>>8&0xf])
		b.WriteByte(digits[v>>4&0xf])
		b.WriteByte(digits[v&0xf])
	}
	return b.String()
}

func truncatedHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:6])
}

// Compute 返回 ClientHello 的 JA4 指纹。
func Compute(h Hello) string {
	ciphers := make([]uint16, 0, len(h.CipherSuites))
	for _, v := range h.CipherSuites {
		if !isGREASE(v) {
			ciphers = append(ciphers, v)
		}
	}
	// 扩展计数包含 SNI 和 ALPN，哈希时不包含。
	extensionCount, hasSNI := 0, false
	hashed := make([]uint16, 0, len(h.Extensions))
	for _, v := range h.Extensions {
		if isGREASE(v) {
			continue
		}
		extensionCount++
		switch v {
		case extensionServerName:
			hasSNI = true
		case extensionALPN:
		default:
			hashed = append(hashed, v)
		}
	}
	signatures := make([]uint16, 0, len(h.SignatureSchemes))
	for _, v := range h.SignatureSchemes {
		if !isGREASE(v) {
			signatures = append(signatures, v)
		}
	}

	var b strings.Builder
	b.Grow(36)
	if h.QUIC {
		b.WriteByte('q')
	} else {
		b.WriteByte('t')
	}
	b.WriteString(versionCode(h.Versions))
	if hasSNI {
		b.WriteByte('d')
	} else {
		b.WriteByte('i')
	}
	b.WriteString(twoDigits(len(ciphers)))
	b.WriteString(twoDigits(extensionCount))
	b.WriteString(alpnCode(h.ALPN))
	b.WriteByte('_')
	if len(ciphers) == 0 {
		b.WriteString(emptyHash)
	} else {
		b.WriteString(truncatedHash(hexList(ciphers, true)))
	}
	b.WriteByte('_')
	if extensionCount == 0 {
		b.WriteString(emptyHash)
	} else {
		list := hexList(hashed, true)
		if len(signatures) > 0 {
			list += "_" + hexList(signatures, false)
		}
		b.WriteString(truncatedHash(list))
	}
	return b.String()
}

// FromClientHello 由标准库握手回调给出的 ClientHello 信息计算 JA4。
func FromClientHello(info *tls.ClientHelloInfo) string {
	signatures := make([]uint16, len(info.SignatureSchemes))
	for i, v := range info.SignatureSchemes {
		signatures[i] = uint16(v)
	}
	return Compute(Hello{
		Versions:         info.SupportedVersions,
		CipherSuites:     info.CipherSuites,
		Extensions:       info.Extensions,
		ALPN:             info.SupportedProtos,
		SignatureSchemes: signatures,
	})
}
