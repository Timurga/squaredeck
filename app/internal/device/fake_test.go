package device

import (
	"bufio"
	"encoding/json"
	"net"
	"testing"
)

// fakeScreen plays the device side of the protocol over an in-memory pipe.
// reply is called for every message the app sends and returns the lines to
// answer with (raw, so tests can also send noise).
type fakeScreen struct {
	t        *testing.T
	conn     net.Conn
	received chan Message
}

func newFakeScreen(t *testing.T, reply func(Message) []string) (*fakeScreen, net.Conn) {
	t.Helper()
	appSide, screenSide := net.Pipe()
	f := &fakeScreen{t: t, conn: screenSide, received: make(chan Message, 16)}
	go func() {
		sc := bufio.NewScanner(screenSide)
		sc.Buffer(nil, MaxLine)
		for sc.Scan() {
			var m Message
			if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
				t.Errorf("screen got a line that is not JSON: %q", sc.Text())
				return
			}
			f.received <- m
			for _, line := range reply(m) {
				if _, err := screenSide.Write([]byte(line + "\n")); err != nil {
					return
				}
			}
		}
	}()
	t.Cleanup(func() {
		appSide.Close()
		screenSide.Close()
	})
	return f, appSide
}

// standardReply answers like working firmware 0.1.0 on a 480×480 screen.
func standardReply(m Message) []string {
	switch m.T {
	case TypeHello:
		return []string{`{"t":"hello","proto":1,"fw":"0.1.0","screen":[480,480],"free":3145728}`}
	case TypeLayout:
		b, _ := json.Marshal(Message{T: TypeAck, Seq: m.Seq})
		return []string{string(b)}
	}
	return nil
}
