// Package layout reads, checks and writes layout.json, the file that tells the
// device what to draw. The format is described by schema/layout.schema.json and
// docs/layout.md; this package mirrors the schema and adds the checks a JSON
// Schema cannot express, such as unique ids and widgets that fit on the screen.
package layout

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Version is the only layout format version this package understands.
const Version = 1

// Default screen size: Guition ESP32-S3-4848S040.
const (
	DefaultWidth  = 480
	DefaultHeight = 480
)

// Layout is the whole layout.json document.
type Layout struct {
	Schema  string  `json:"$schema,omitempty"`
	Version int     `json:"version"`
	Screen  *Screen `json:"screen,omitempty"`
	Theme   *Theme  `json:"theme,omitempty"`
	Pages   []Page  `json:"pages"`
}

// Screen is the display size in pixels.
type Screen struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Theme holds the default colours. Each widget may override them with Style.
type Theme struct {
	Background string `json:"background,omitempty"`
	Foreground string `json:"foreground,omitempty"`
	Accent     string `json:"accent,omitempty"`
	Muted      string `json:"muted,omitempty"`
}

// Page is one screen the user swipes between.
type Page struct {
	ID         string   `json:"id"`
	Title      string   `json:"title,omitempty"`
	Background string   `json:"background,omitempty"`
	Widgets    []Widget `json:"widgets"`
}

// WidgetType names one of the widgets built into the firmware.
type WidgetType string

// Built-in widget types.
const (
	Label  WidgetType = "label"
	Value  WidgetType = "value"
	Arc    WidgetType = "arc"
	Bar    WidgetType = "bar"
	Chart  WidgetType = "chart"
	Button WidgetType = "button"
	Image  WidgetType = "image"
	Clock  WidgetType = "clock"
)

// Widget is one element on a page. All widget types share this struct; which
// fields a type uses is listed in widgetFields and in docs/layout.md.
type Widget struct {
	ID    string     `json:"id"`
	Type  WidgetType `json:"type"`
	X     int        `json:"x"`
	Y     int        `json:"y"`
	W     int        `json:"w"`
	H     int        `json:"h"`
	Style *Style     `json:"style,omitempty"`

	Text       string      `json:"text,omitempty"`
	Bind       string      `json:"bind,omitempty"`
	Title      string      `json:"title,omitempty"`
	Unit       string      `json:"unit,omitempty"`
	Decimals   *int        `json:"decimals,omitempty"`
	Min        *float64    `json:"min,omitempty"`
	Max        *float64    `json:"max,omitempty"`
	Thresholds []Threshold `json:"thresholds,omitempty"`
	Vertical   bool        `json:"vertical,omitempty"`
	Points     int         `json:"points,omitempty"`
	Icon       string      `json:"icon,omitempty"`
	Action     *Action     `json:"action,omitempty"`
	Src        string      `json:"src,omitempty"`
	Seconds    bool        `json:"seconds,omitempty"`
	Date       bool        `json:"date,omitempty"`
}

// Style overrides the theme for one widget.
type Style struct {
	Color      string `json:"color,omitempty"`
	Background string `json:"background,omitempty"`
	Border     string `json:"border,omitempty"`
	Radius     *int   `json:"radius,omitempty"`
	FontSize   int    `json:"fontSize,omitempty"`
	Align      string `json:"align,omitempty"`
}

// Threshold switches the widget to Color from the value At upwards.
type Threshold struct {
	At    float64 `json:"at"`
	Color string  `json:"color"`
}

// ActionType names what a button does.
type ActionType string

// Action types. The device handles Page itself; the app on the PC handles the rest.
const (
	Run    ActionType = "run"
	Hotkey ActionType = "hotkey"
	Media  ActionType = "media"
	ToPage ActionType = "page"
	Event  ActionType = "event"
)

// Action is what happens when a button is tapped.
type Action struct {
	Type   ActionType `json:"type"`
	Target string     `json:"target,omitempty"`
	Args   string     `json:"args,omitempty"`
	Keys   string     `json:"keys,omitempty"`
	Key    string     `json:"key,omitempty"`
	Page   string     `json:"page,omitempty"`
	Name   string     `json:"name,omitempty"`
}

// Parse decodes layout.json and checks it. Unknown fields are an error, so a
// typo in the file is reported instead of silently ignored.
func Parse(data []byte) (*Layout, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var l Layout
	if err := dec.Decode(&l); err != nil {
		return nil, fmt.Errorf("layout: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("layout: unexpected data after the JSON document")
	}
	if err := l.Validate(); err != nil {
		return nil, err
	}
	return &l, nil
}

// Marshal writes the layout as indented JSON, the form the editor saves.
func (l *Layout) Marshal() ([]byte, error) {
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// ScreenSize returns the screen size, falling back to the default board.
func (l *Layout) ScreenSize() (width, height int) {
	if l.Screen == nil {
		return DefaultWidth, DefaultHeight
	}
	return l.Screen.Width, l.Screen.Height
}

// Widget finds a widget by id on any page.
func (l *Layout) Widget(id string) (*Widget, bool) {
	for p := range l.Pages {
		for w := range l.Pages[p].Widgets {
			if l.Pages[p].Widgets[w].ID == id {
				return &l.Pages[p].Widgets[w], true
			}
		}
	}
	return nil, false
}

// Bindings lists every data key the layout shows, without repeats, in the
// order they first appear. The app sends only these keys to the device.
func (l *Layout) Bindings() []string {
	seen := map[string]bool{}
	var keys []string
	for _, p := range l.Pages {
		for _, w := range p.Widgets {
			if w.Bind != "" && !seen[w.Bind] {
				seen[w.Bind] = true
				keys = append(keys, w.Bind)
			}
		}
	}
	return keys
}
