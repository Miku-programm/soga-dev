package h2

import (
	"io"
	"net/http"
	"reflect"
	"testing"
	"time"
)

type closeOrderWriter struct {
	events   *[]string
	finished bool
}

func (*closeOrderWriter) Header() http.Header         { return make(http.Header) }
func (*closeOrderWriter) Write(p []byte) (int, error) { return len(p), nil }
func (*closeOrderWriter) WriteHeader(int)             {}
func (w *closeOrderWriter) Flush() {
	*w.events = append(*w.events, "flush")
	if w.finished {
		panic("Header called after Handler finished")
	}
}

type closeOrderBody struct{ events *[]string }

func (*closeOrderBody) Read([]byte) (int, error) { return 0, io.EOF }
func (b *closeOrderBody) Close() error           { *b.events = append(*b.events, "body.close"); return nil }

// 原 0x18b528b 先调用取消回调，0x18b52e0 再 Flush，0x18b52f7 关闭 Body；正常关闭保留这一顺序。
// 原代码不防护"处理函数已返回后再 Flush"，HTTP/2 下会 panic 并让进程崩溃；
// 现在处理函数返回前会标记结束，之后的 Close 跳过 Flush，只关闭 Body。
func TestCloseCallbackFlushBodyOrder(t *testing.T) {
	for _, handlerFinished := range []bool{false, true} {
		var events []string
		w := &closeOrderWriter{events: &events, finished: handlerFinished}
		c := &IwDQb32fnlH9{oC5aEPzrec9w: w, px3ua9JUg: &http.Request{Body: &closeOrderBody{&events}}}
		c.g2MwZxLFm_YD = func() { events = append(events, "cancel") }
		if handlerFinished {
			c.finishHandler()
		}
		want := []string{"cancel", "flush", "body.close"}
		if handlerFinished {
			want = []string{"cancel", "body.close"}
		}
		if err := c.Close(); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(events, want) || !c.fMRTh247ym2l {
			t.Fatal(handlerFinished, events, c.fMRTh247ym2l)
		}
		if !c.TryLock() {
			t.Fatal("deferred unlock lost")
		}
		c.Unlock()
		if err := c.Close(); err != nil || !reflect.DeepEqual(events, want) {
			t.Fatal("second close", events, err)
		}
		if handlerFinished {
			if _, err := c.Write([]byte("x")); err != io.ErrClosedPipe {
				t.Fatal("write after handler finished:", err)
			}
		}
	}
}

// 处理函数在 Close 持锁期间不能标记结束并返回：Flush 必须先完成。
func TestHandlerWaitsForCloseFlush(t *testing.T) {
	var events []string
	w := &closeOrderWriter{events: &events}
	c := &IwDQb32fnlH9{oC5aEPzrec9w: w, px3ua9JUg: &http.Request{Body: &closeOrderBody{&events}}}
	handlerReturned := make(chan struct{})
	started := make(chan struct{})
	c.g2MwZxLFm_YD = func() {
		// 模拟真实处理函数：被取消唤醒后立刻尝试结束。
		go func() {
			close(started)
			c.finishHandler()
			w.finished = true
			close(handlerReturned)
		}()
		<-started
		time.Sleep(20 * time.Millisecond)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	<-handlerReturned
	if want := []string{"flush", "body.close"}; !reflect.DeepEqual(events, want) {
		t.Fatal(events)
	}
}
