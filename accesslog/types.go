// 本包是原样本机器码和 RTTI 的 Go 源码表示，不是作者文件原文。
// 类型显示名 gVVytqaU7vPq 与实际 uncommon package path NeGeSsM 不同；采用后者。
package accesslog

import (
	"bufio"
	"bytes"
	"net/http"
	"os"
	C "recovered.local/soga/config"
	"strings"
	"time"
)

// RTTI 0x36f6b00 原为 112 字节；末尾新增 accessHost（客户端原始请求的目标主机）
// 和 ja4（用户客户端的 TLS 指纹，仅 ja4_clickhouse 打开时写入 ClickHouse）。
type cUwNbDJ6opWy struct {
	pv0C8wVKLJh  time.Time
	uUbcC0nMK1Z9 string
	iJYI5hR      int
	zBzHxRx4qP0  int64
	c7a4q7l7VIYD string
	mv3eQCXbV    string
	vz3eAFzt     string
	g8o8V93EQtw  int
	accessHost   string
	ja4          string
}

// RTTI 0x36bbf00，48 字节。miyAwzVp.M3X4IS 对应标准 bufio.Writer。
type cToP4Y8 struct {
	uzBEsO7m     *os.File
	wBou6BBU0y2S *bufio.Writer
	wvBqLYlW     string
	kZamhKNX     string
}

// RTTI 0x36ef388，112 字节；原 http.Client 和 bytes.Buffer 的实际类型。
type aGuDZ8NsNT struct {
	jVe51FV      *C.ZNxaPWNlDqa
	yw1h7z1aNajs *http.Client
	bV1jN0ia     string
	egrmDIRRx5   bytes.Buffer
	peQJTFa      int
	q3mZAt       bool
	ixZxkij70Gar time.Time
	// 新增（原结构 112 字节）：构造时快照 ja4_clickhouse，保证 INSERT 列清单与每行 JSON 一致。
	ja4 bool
}

type c5PkGn interface {
	ajkzPuuQ(*strings.Builder, *cUwNbDJ6opWy)
	eyAgzSwv7d()
	t_DddcBjF7()
}
