package device

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

// Info is what the screen says about itself in its hello.
type Info struct {
	Firmware string `json:"firmware"`
	Proto    int    `json:"proto"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Free     int64  `json:"free"`
}

// ErrTimeout means the screen did not answer in time.
var ErrTimeout = errors.New("the screen did not answer; is the squaredeck firmware on it?")

// Client speaks the protocol over any byte stream: a serial port in the app,
// an in-memory pipe in tests.
type Client struct {
	w       io.Writer
	timeout time.Duration
	// OnMessage, if set, gets every message that is not the answer being
	// waited for, such as taps (event) and log lines.
	OnMessage func(Message)

	writeMu   sync.Mutex
	seq       int
	in        chan Message
	done      chan struct{} // closed when the reader stops
	quit      chan struct{} // closed by Close
	closeOnce sync.Once
	readErr   error
}

// NewClient starts reading lines from rw. The reader stops when rw returns an
// error, for example when the port is closed.
func NewClient(rw io.ReadWriter) *Client {
	c := &Client{
		w:       rw,
		timeout: AnswerTimeout,
		in:      make(chan Message, 16),
		done:    make(chan struct{}),
		quit:    make(chan struct{}),
	}
	go c.read(rw)
	return c
}

func (c *Client) read(r io.Reader) {
	defer close(c.done)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 4096), MaxLine)
	for sc.Scan() {
		m, ok := Decode(bytes.TrimSpace(sc.Bytes()))
		if !ok {
			continue
		}
		select {
		case c.in <- m:
		case <-c.quit:
			return
		}
	}
	c.readErr = sc.Err()
	if c.readErr == nil {
		c.readErr = io.EOF
	}
}

func (c *Client) send(m Message) error {
	line, err := Encode(m)
	if err != nil {
		return err
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if _, err := c.w.Write(line); err != nil {
		return fmt.Errorf("writing to the screen: %w", err)
	}
	return nil
}

// wait returns the first message that match accepts. Others go to OnMessage.
func (c *Client) wait(match func(Message) bool) (Message, error) {
	timer := time.NewTimer(c.timeout)
	defer timer.Stop()
	for {
		select {
		case m := <-c.in:
			if match(m) {
				return m, nil
			}
			if c.OnMessage != nil {
				c.OnMessage(m)
			}
		case <-c.done:
			// The stream ended; look through what was read before it did.
			for {
				select {
				case m := <-c.in:
					if match(m) {
						return m, nil
					}
				default:
					return Message{}, fmt.Errorf("the connection to the screen closed: %w", c.readErr)
				}
			}
		case <-timer.C:
			return Message{}, ErrTimeout
		}
	}
}

// Hello introduces the app and returns what the screen reports about itself.
func (c *Client) Hello() (Info, error) {
	if err := c.send(Message{T: TypeHello, Proto: ProtocolVersion}); err != nil {
		return Info{}, err
	}
	m, err := c.wait(func(m Message) bool { return m.T == TypeHello })
	if err != nil {
		return Info{}, err
	}
	info := Info{Firmware: m.FW, Proto: m.Proto, Free: m.Free}
	if len(m.Screen) == 2 {
		info.Width, info.Height = m.Screen[0], m.Screen[1]
	}
	switch {
	case m.Proto < ProtocolVersion:
		return info, fmt.Errorf("the screen runs firmware %s (protocol %d); this app needs protocol %d, so update the firmware",
			m.FW, m.Proto, ProtocolVersion)
	case m.Proto > ProtocolVersion:
		return info, fmt.Errorf("the screen runs firmware %s (protocol %d), newer than this app (protocol %d); update the app",
			m.FW, m.Proto, ProtocolVersion)
	}
	return info, nil
}

// Close stops the reader if it is waiting to hand over a message. Close the
// stream itself as well, so a reader blocked in Read returns.
func (c *Client) Close() {
	c.closeOnce.Do(func() { close(c.quit) })
}

// SendLayout sends a layout (compact JSON) and waits until the screen has stored it.
func (c *Client) SendLayout(layoutJSON []byte) error {
	return c.request(Message{T: TypeLayout, Layout: layoutJSON})
}

// request sends a message that the screen answers with ack or err.
func (c *Client) request(m Message) error {
	c.seq++
	m.Seq = c.seq
	if err := c.send(m); err != nil {
		return err
	}
	answer, err := c.wait(func(a Message) bool {
		return (a.T == TypeAck || a.T == TypeErr) && a.Seq == m.Seq
	})
	if err != nil {
		return err
	}
	if answer.T == TypeErr {
		return fmt.Errorf("the screen refused the %s: %s", m.T, answer.Msg)
	}
	return nil
}
