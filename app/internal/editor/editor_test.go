package editor

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Timurga/squaredeck/app/internal/device"
)

func example(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../../schema/examples/default.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestValidate(t *testing.T) {
	if p := Validate(example(t)); p == nil || len(p) != 0 {
		t.Fatalf("Validate(example) = %#v, want an empty, non-nil list", p)
	}

	bad := strings.Replace(example(t), `"id": "cpuClock"`, `"id": "cpuTemp"`, 1)
	p := Validate(bad)
	if len(p) != 1 || !strings.HasPrefix(p[0].Path, "pages[0].widgets[") || !strings.Contains(p[0].Message, "cpuTemp") {
		t.Fatalf("Validate(duplicate id) = %+v", p)
	}

	p = Validate(`{"version": 1, "pages": [], "colour": "red"}`)
	if len(p) != 1 || p[0].Path != "" || !strings.Contains(p[0].Message, "colour") {
		t.Fatalf("Validate(unknown field) = %+v", p)
	}
}

func TestProblemJSON(t *testing.T) {
	b, err := json.Marshal(Validate(`{"version": 2, "pages": []}`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"path":"version"`) || !strings.Contains(string(b), `"message":`) {
		t.Fatalf("problems as JSON = %s, the editor reads path and message", b)
	}
}

func TestCompact(t *testing.T) {
	data, err := Compact(example(t))
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(string(data), "\n") || strings.Contains(string(data), "$schema") {
		t.Fatalf("Compact kept newlines or $schema: %.120s…", data)
	}
	if _, err := Compact(`{"version": 1}`); err == nil {
		t.Fatal("Compact accepted a layout with no pages")
	}
}

func TestReadWriteFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "layout.json")
	if err := WriteFile(path, "first"); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, "second"); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil || got != "second" {
		t.Fatalf("ReadFile = %q, %v", got, err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("WriteFile left temporary files: %v", entries)
	}

	big := filepath.Join(dir, "big.json")
	if err := os.WriteFile(big, make([]byte, MaxFileSize+1), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(big); err == nil {
		t.Fatal("ReadFile accepted a file over MaxFileSize")
	}
}

// fakePort answers like firmware 0.1.0 on a screen of the given size and
// records the layout it receives.
func fakePort(t *testing.T, width, height int, got *device.Message) Opener {
	return func(string) (io.ReadWriteCloser, error) {
		app, screen := net.Pipe()
		go func() {
			defer screen.Close()
			sc := bufio.NewScanner(screen)
			sc.Buffer(nil, device.MaxLine)
			for sc.Scan() {
				var m device.Message
				if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
					t.Errorf("bad line %q", sc.Text())
					return
				}
				var answer device.Message
				switch m.T {
				case device.TypeHello:
					answer = device.Message{T: device.TypeHello, Proto: 1, FW: "0.1.0", Screen: []int{width, height}}
				case device.TypeLayout:
					*got = m
					answer = device.Message{T: device.TypeAck, Seq: m.Seq}
				}
				line, _ := device.Encode(answer)
				if _, err := screen.Write(line); err != nil {
					return
				}
			}
		}()
		return app, nil
	}
}

func TestSend(t *testing.T) {
	var got device.Message
	s := &Sender{Open: fakePort(t, 480, 480, &got)}
	info, err := s.Send("COM3", example(t))
	if err != nil {
		t.Fatal(err)
	}
	if info.Firmware != "0.1.0" || info.Width != 480 {
		t.Fatalf("Send info = %+v", info)
	}
	want, _ := Compact(example(t))
	if string(got.Layout) != string(want) {
		t.Fatalf("screen got %.80s…, want the compact layout", got.Layout)
	}
}

func TestSendChecksFirst(t *testing.T) {
	opened := false
	s := &Sender{Open: func(string) (io.ReadWriteCloser, error) {
		opened = true
		return nil, errors.New("should not open")
	}}
	if _, err := s.Send("COM3", `{"version": 1, "pages": []}`); err == nil {
		t.Fatal("Send accepted an invalid layout")
	}
	if opened {
		t.Fatal("Send opened the port for an invalid layout")
	}
}

func TestSendRefusesWrongScreenSize(t *testing.T) {
	var got device.Message
	s := &Sender{Open: fakePort(t, 320, 240, &got)}
	_, err := s.Send("COM3", example(t))
	if err == nil || !strings.Contains(err.Error(), "320×240") {
		t.Fatalf("Send error = %v, want a screen size mismatch", err)
	}
	if got.T != "" {
		t.Fatal("the layout was sent to a screen of the wrong size")
	}
}
