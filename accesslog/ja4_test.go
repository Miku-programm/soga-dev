package accesslog

import (
	"strings"
	"testing"
	"time"

	C "recovered.local/soga/config"
)

const sampleJA4 = "t13d1516h2_8daaf6152771_e5627efa2ab1"

// ja4_clickhouse 打开时，访问日志表的 INSERT 列清单、每行 JSON 和补列语句都带 ja4；
// 关闭时与之前完全一致。建表语句始终不含该列，由 ALTER 按需补上。
func TestClickHouseJA4Column(t *testing.T) {
	oldPath := C.ConfigurationPath()
	defer C.MkwNWciPHS(oldPath)
	record := &cUwNbDJ6opWy{time.Unix(123, 0), "tcp", 7, 42, "1.2.3.4", "host", "::1", 443, "access", sampleJA4}
	for _, enabled := range []bool{false, true} {
		extra := "access_log_mode=clickhouse\naccess_log_clickhouse_addr=http://127.0.0.1:1\n"
		if enabled {
			extra += "ja4_clickhouse=true\n"
		}
		loadAccessFixture(t, t.TempDir(), false, extra)
		s := z12Z6AW7z().(*aGuDZ8NsNT)
		var b strings.Builder
		s.ajkzPuuQ(&b, record)
		row := s.egrmDIRRx5.String()
		s.egrmDIRRx5.Reset()
		s.peQJTFa = 0
		hasColumn := strings.Contains(s.bV1jN0ia, "dest_port%2C+ja4%29")
		hasField := strings.HasSuffix(row, `,"dest_port":443,"ja4":"`+sampleJA4+"\"}\n")
		if s.ja4 != enabled || hasColumn != enabled || hasField != enabled {
			t.Fatalf("enabled=%v: flag=%v query=%q row=%q", enabled, s.ja4, s.bV1jN0ia, row)
		}
		if !enabled && !strings.HasSuffix(row, `,"dest_port":443}`+"\n") {
			t.Fatalf("disabled row changed: %q", row)
		}
		if strings.Contains(s.fJMhCf(), "ja4") {
			t.Fatal("CREATE TABLE must stay unchanged; the column is added by ALTER only when enabled")
		}
	}
	s := &aGuDZ8NsNT{jVe51FV: &C.ZNxaPWNlDqa{ZH4VO_H4JZ: "db", IJFBj1lIX: "logs"}}
	if got := s.addJA4Column(); got != "ALTER TABLE `db`.`logs` ADD COLUMN IF NOT EXISTS ja4 String DEFAULT '' AFTER dest_port" {
		t.Fatal(got)
	}
}

// ja4_logs_enable 单独打开不影响 ClickHouse 的列；本地文件格式始终不变。
func TestJA4LogsSwitchDoesNotChangeAccessLogFormat(t *testing.T) {
	oldPath := C.ConfigurationPath()
	defer C.MkwNWciPHS(oldPath)
	loadAccessFixture(t, t.TempDir(), false, "access_log_mode=clickhouse\naccess_log_clickhouse_addr=http://127.0.0.1:1\nja4_logs_enable=true\n")
	if s := z12Z6AW7z().(*aGuDZ8NsNT); s.ja4 || strings.Contains(s.bV1jN0ia, "ja4") {
		t.Fatalf("query %q", s.bV1jN0ia)
	}
}
