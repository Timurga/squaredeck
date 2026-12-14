package device

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestEncodeDecode(t *testing.T) {
	line, err := Encode(Message{T: TypeLayout, Seq: 3, Layout: json.RawMessage(`{"version":1}`)})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"t":"layout","seq":3,"layout":{"version":1}}` + "\n"; string(line) != want {
		t.Fatalf("Encode = %q, want %q", line, want)
	}
	m, ok := Decode(line[:len(line)-1])
	if !ok || m.T != TypeLayout || m.Seq != 3 {
		t.Fatalf("Decode = %+v, %v", m, ok)
	}
}

func TestDecodeSkipsNoise(t *testing.T) {
	for _, line := range []string{
		"",
		"ESP-ROM:esp32s3-20210327",
		"{not json",
		`{"seq":1}`, // no type
		"[1,2,3]",
	} {
		if _, ok := Decode([]byte(line)); ok {
			t.Errorf("Decode(%q) accepted a line that is not a message", line)
		}
	}
}

func TestEncodeRejectsHugeMessages(t *testing.T) {
	big := json.RawMessage(`"` + strings.Repeat("x", MaxLine) + `"`)
	if _, err := Encode(Message{T: TypeLayout, Layout: big}); err == nil {
		t.Fatal("Encode accepted a message longer than MaxLine")
	}
}

func TestHelloAndSendLayout(t *testing.T) {
	screen, conn := newFakeScreen(t, standardReply)
	c := NewClient(conn)
	defer c.Close()

	info, err := c.Hello()
	if err != nil {
		t.Fatal(err)
	}
	if info != (Info{Firmware: "0.1.0", Proto: 1, Width: 480, Height: 480, Free: 3145728}) {
		t.Fatalf("Hello = %+v", info)
	}
	if m := <-screen.received; m.T != TypeHello || m.Proto != ProtocolVersion {
		t.Fatalf("screen got %+v, want hello with proto %d", m, ProtocolVersion)
	}

	if err := c.SendLayout([]byte(`{"version":1,"pages":[]}`)); err != nil {
		t.Fatal(err)
	}
	m := <-screen.received
	if m.T != TypeLayout || m.Seq != 1 || string(m.Layout) != `{"version":1,"pages":[]}` {
		t.Fatalf("screen got %+v", m)
	}
	if err := c.SendLayout([]byte(`{"version":1,"pages":[]}`)); err != nil {
		t.Fatal(err)
	}
	if m := <-screen.received; m.Seq != 2 {
		t.Fatalf("second request has seq %d, want 2", m.Seq)
	}
}

func TestOtherMessagesWhileWaiting(t *testing.T) {
	_, conn := newFakeScreen(t, func(m Message) []string {
		if m.T != TypeHello {
			return nil
		}
		return []string{
			"ESP-ROM:esp32s3-20210327", // boot noise is skipped
			`{"t":"log","msg":"booted"}`,
			`{"t":"event","id":"cs2","ev":"click"}`,
			`{"t":"ack","seq":99}`, // an answer to something else
			`{"t":"hello","proto":1,"fw":"0.1.0","screen":[480,480]}`,
		}
	})
	c := NewClient(conn)
	defer c.Close()
	var others []string
	c.OnMessage = func(m Message) { others = append(others, m.T) }

	if _, err := c.Hello(); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(others, ","); got != "log,event,ack" {
		t.Fatalf("OnMessage got %s, want log,event,ack", got)
	}
}

func TestScreenRefusesLayout(t *testing.T) {
	_, conn := newFakeScreen(t, func(m Message) []string {
		b, _ := json.Marshal(Message{T: TypeErr, Seq: m.Seq, Msg: "layout too big"})
		return []string{string(b)}
	})
	c := NewClient(conn)
	defer c.Close()
	err := c.SendLayout([]byte(`{}`))
	if err == nil || !strings.Contains(err.Error(), "layout too big") {
		t.Fatalf("SendLayout error = %v, want the screen's message", err)
	}
}

func TestTimeout(t *testing.T) {
	_, conn := newFakeScreen(t, func(Message) []string { return nil })
	c := NewClient(conn)
	defer c.Close()
	c.timeout = 50 * time.Millisecond
	if _, err := c.Hello(); !errors.Is(err, ErrTimeout) {
		t.Fatalf("Hello error = %v, want ErrTimeout", err)
	}
}

func TestProtocolMismatch(t *testing.T) {
	for _, tc := range []struct {
		proto int
		want  string
	}{
		{0, "update the firmware"},
		{2, "update the app"},
	} {
		_, conn := newFakeScreen(t, func(Message) []string {
			b, _ := json.Marshal(Message{T: TypeHello, Proto: tc.proto, FW: "9.9.9"})
			return []string{string(b)}
		})
		c := NewClient(conn)
		_, err := c.Hello()
		c.Close()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("proto %d: error = %v, want %q", tc.proto, err, tc.want)
		}
	}
}

func TestConnectionClosed(t *testing.T) {
	_, conn := newFakeScreen(t, func(Message) []string { return nil })
	c := NewClient(conn)
	defer c.Close()
	go func() {
		time.Sleep(20 * time.Millisecond)
		conn.Close()
	}()
	_, err := c.Hello()
	if err == nil || errors.Is(err, ErrTimeout) || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("Hello error = %v, want a closed-connection error", err)
	}
}
