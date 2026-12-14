// Package device talks to the squaredeck screen over its USB serial port with
// the line-based JSON protocol described in docs/protocol.md.
package device

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	// ProtocolVersion is the protocol this app speaks; see "Versioning" in docs/protocol.md.
	ProtocolVersion = 1
	// MaxLine is the longest line either side accepts, newline included.
	MaxLine = 128 * 1024
	// AnswerTimeout is how long the app waits for an ack, err or hello.
	AnswerTimeout = 2 * time.Second
)

// Message types (the "t" field).
const (
	TypeHello  = "hello"
	TypeLayout = "layout"
	TypeAck    = "ack"
	TypeErr    = "err"
	TypeEvent  = "event"
	TypePage   = "page"
	TypeLog    = "log"
)

// Message is one line of the protocol. Only the fields its type uses are set.
type Message struct {
	T      string          `json:"t"`
	Seq    int             `json:"seq,omitempty"`
	Proto  int             `json:"proto,omitempty"`
	FW     string          `json:"fw,omitempty"`
	Screen []int           `json:"screen,omitempty"`
	Free   int64           `json:"free,omitempty"`
	Msg    string          `json:"msg,omitempty"`
	ID     string          `json:"id,omitempty"`
	Ev     string          `json:"ev,omitempty"`
	Layout json.RawMessage `json:"layout,omitempty"`
}

// Encode turns a message into one protocol line, newline included.
func Encode(m Message) ([]byte, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	if len(b)+1 > MaxLine {
		return nil, fmt.Errorf("the %s message is %d KB; the screen accepts at most %d KB per message",
			m.T, (len(b)+1+1023)/1024, MaxLine/1024)
	}
	return append(b, '\n'), nil
}

// Decode reads one line from the device. Lines that are not protocol messages,
// such as the ESP32 boot log, give ok == false and should be skipped.
func Decode(line []byte) (m Message, ok bool) {
	if len(line) == 0 || line[0] != '{' {
		return Message{}, false
	}
	if err := json.Unmarshal(line, &m); err != nil || m.T == "" {
		return Message{}, false
	}
	return m, true
}
