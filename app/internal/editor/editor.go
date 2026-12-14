// Package editor is the Go side of the visual editor: it checks layouts, reads
// and writes layout files, and sends layouts to the screen. The Wails window
// in package main only adds the native file dialogs on top.
package editor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/Timurga/squaredeck/app/internal/device"
	"github.com/Timurga/squaredeck/app/internal/layout"
)

// MaxFileSize keeps the editor from loading something that is clearly not a layout.
const MaxFileSize = 4 << 20

// Validate checks a layout and lists every problem; the list is empty, never
// nil, when the layout is valid, so JavaScript gets [] rather than null.
func Validate(doc string) []layout.Problem {
	_, err := layout.Parse([]byte(doc))
	return problems(err)
}

func problems(err error) []layout.Problem {
	if err == nil {
		return []layout.Problem{}
	}
	var ve *layout.ValidationError
	if errors.As(err, &ve) {
		return ve.Problems
	}
	return []layout.Problem{{Path: "", Message: err.Error()}}
}

// Compact checks a layout and returns it as one line of JSON, the way it is
// sent to the screen. The $schema hint is dropped: it only helps text editors.
func Compact(doc string) ([]byte, error) {
	_, data, err := compact(doc)
	return data, err
}

func compact(doc string) (*layout.Layout, []byte, error) {
	l, err := layout.Parse([]byte(doc))
	if err != nil {
		return nil, nil, err
	}
	l.Schema = ""
	data, err := json.Marshal(l)
	return l, data, err
}

// ReadFile reads a layout file for the editor. The content is not checked
// here: the editor shows a broken file's problems instead of refusing it.
func ReadFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	if err != nil {
		return "", err
	}
	if len(b) > MaxFileSize {
		return "", fmt.Errorf("%s is bigger than %d MB; is it a layout?", filepath.Base(path), MaxFileSize>>20)
	}
	return string(b), nil
}

// WriteFile saves a layout. It writes a temporary file next to the target and
// renames it, so a crash never leaves a half-written layout behind.
func WriteFile(path, content string) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".squaredeck-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Opener opens the screen's port. device.Open in the app; a pipe in tests.
type Opener func(name string) (io.ReadWriteCloser, error)

// Sender sends layouts to the screen, one at a time.
type Sender struct {
	Open Opener
	mu   sync.Mutex
}

// NewSender returns a Sender that uses real serial ports.
func NewSender() *Sender {
	return &Sender{Open: func(name string) (io.ReadWriteCloser, error) { return device.Open(name) }}
}

// Send checks the layout, then sends it to the screen on the given port and
// waits until the screen has stored it. It returns what the screen reported.
func (s *Sender) Send(port, doc string) (device.Info, error) {
	l, data, err := compact(doc)
	if err != nil {
		return device.Info{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	conn, err := s.Open(port)
	if err != nil {
		return device.Info{}, err
	}
	defer conn.Close()
	c := device.NewClient(conn)
	defer c.Close()

	info, err := c.Hello()
	if err != nil {
		return info, err
	}
	if w, h := l.ScreenSize(); info.Width > 0 && (w != info.Width || h != info.Height) {
		return info, fmt.Errorf("the layout is for a %d×%d screen, but this screen is %d×%d", w, h, info.Width, info.Height)
	}
	if err := c.SendLayout(data); err != nil {
		return info, err
	}
	return info, nil
}
