package layout

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Limits shared with schema/layout.schema.json and the firmware.
const (
	MaxPages          = 16
	MaxWidgetsPerPage = 64
	MaxThresholds     = 4
	MinScreenSide     = 64
	MaxScreenSide     = 1024
	MinChartPoints    = 10
	MaxChartPoints    = 240
	MaxDecimals       = 3
	MaxRadius         = 512
	maxTitleLen       = 64
	maxTextLen        = 256
	maxUnitLen        = 16
	maxTargetLen      = 512
	maxDataKeyLen     = 64
	maxHotkeyLen      = 64
)

var (
	idRe      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,31}$`)
	colorRe   = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	dataKeyRe = regexp.MustCompile(`^[a-z0-9_]+(\.[a-z0-9_]+)*$`)
	assetRe   = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]{0,63}\.(png|jpg|jpeg)$`)
	hotkeyRe  = regexp.MustCompile(`^[a-z0-9]+(\+[a-z0-9]+)*$`)

	fontSizes = []int{14, 18, 24, 32, 48}
	aligns    = []string{"left", "center", "right"}
	mediaKeys = []string{"play_pause", "next", "previous", "volume_up", "volume_down", "mute"}
)

// widgetFields lists the type-specific fields each widget type may use.
// id, type, x, y, w, h and style are allowed for every type.
var widgetFields = map[WidgetType][]string{
	Label:  {"text"},
	Value:  {"bind", "title", "unit", "decimals", "thresholds"},
	Arc:    {"bind", "min", "max", "title", "unit", "decimals", "thresholds"},
	Bar:    {"bind", "min", "max", "title", "vertical", "thresholds"},
	Chart:  {"bind", "min", "max", "title", "points"},
	Button: {"text", "icon", "action"},
	Image:  {"src"},
	Clock:  {"seconds", "date"},
}

// Problem is one thing wrong with a layout, with the JSON path where it is.
type Problem struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

func (p Problem) String() string { return p.Path + ": " + p.Message }

// ValidationError lists every problem found, so the editor can show them all at once.
type ValidationError struct {
	Problems []Problem
}

func (e *ValidationError) Error() string {
	lines := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		lines[i] = p.String()
	}
	return "layout is not valid:\n  " + strings.Join(lines, "\n  ")
}

type checker struct {
	problems []Problem
}

func (c *checker) addf(path, format string, args ...any) {
	c.problems = append(c.problems, Problem{Path: path, Message: fmt.Sprintf(format, args...)})
}

func (c *checker) color(path, v string) {
	if v != "" && !colorRe.MatchString(v) {
		c.addf(path, "%q is not a colour like #4CC2FF", v)
	}
}

func (c *checker) maxLen(path, v string, n int) {
	if utf8.RuneCountInString(v) > n {
		c.addf(path, "longer than %d characters", n)
	}
}

func (c *checker) required(path, v string) bool {
	if v == "" {
		c.addf(path, "is required")
		return false
	}
	return true
}

// Validate checks the layout against the schema rules and the rules the schema
// cannot express. It returns a *ValidationError listing every problem, or nil.
func (l *Layout) Validate() error {
	c := &checker{}

	if l.Version != Version {
		c.addf("version", "must be %d, got %d", Version, l.Version)
	}
	if l.Screen != nil {
		for _, side := range []struct {
			name string
			v    int
		}{{"width", l.Screen.Width}, {"height", l.Screen.Height}} {
			if side.v < MinScreenSide || side.v > MaxScreenSide {
				c.addf("screen."+side.name, "must be between %d and %d", MinScreenSide, MaxScreenSide)
			}
		}
	}
	if t := l.Theme; t != nil {
		c.color("theme.background", t.Background)
		c.color("theme.foreground", t.Foreground)
		c.color("theme.accent", t.Accent)
		c.color("theme.muted", t.Muted)
	}

	switch {
	case len(l.Pages) == 0:
		c.addf("pages", "needs at least one page")
	case len(l.Pages) > MaxPages:
		c.addf("pages", "at most %d pages fit in the firmware", MaxPages)
	}

	pageIDs := map[string]bool{}
	for i, p := range l.Pages {
		path := fmt.Sprintf("pages[%d]", i)
		if !idRe.MatchString(p.ID) {
			c.addf(path+".id", "%q is not a valid id (a letter, then letters, digits, _ or -, up to 32)", p.ID)
		} else if pageIDs[p.ID] {
			c.addf(path+".id", "page id %q is used twice", p.ID)
		}
		pageIDs[p.ID] = true
		c.maxLen(path+".title", p.Title, maxTitleLen)
		c.color(path+".background", p.Background)
		if len(p.Widgets) > MaxWidgetsPerPage {
			c.addf(path+".widgets", "at most %d widgets fit on a page", MaxWidgetsPerPage)
		}
	}

	width, height := l.ScreenSize()
	widgetIDs := map[string]string{}
	for i, p := range l.Pages {
		for j := range p.Widgets {
			w := &p.Widgets[j]
			path := fmt.Sprintf("pages[%d].widgets[%d]", i, j)
			if !idRe.MatchString(w.ID) {
				c.addf(path+".id", "%q is not a valid id (a letter, then letters, digits, _ or -, up to 32)", w.ID)
			} else if first, dup := widgetIDs[w.ID]; dup {
				// The device reports taps by widget id, so ids must be unique across all pages.
				c.addf(path+".id", "widget id %q is already used at %s", w.ID, first)
			} else {
				widgetIDs[w.ID] = path
			}
			c.widget(path, w, width, height, pageIDs)
		}
	}

	if len(c.problems) > 0 {
		return &ValidationError{Problems: c.problems}
	}
	return nil
}

func (c *checker) widget(path string, w *Widget, width, height int, pageIDs map[string]bool) {
	allowed, known := widgetFields[w.Type]
	if !known {
		c.addf(path+".type", "unknown widget type %q", w.Type)
		return
	}

	switch {
	case w.X < 0 || w.Y < 0:
		c.addf(path, "x and y must not be negative")
	case w.W < 1 || w.H < 1:
		c.addf(path, "w and h must be at least 1")
	case w.X+w.W > width || w.Y+w.H > height:
		c.addf(path, "does not fit on the %dx%d screen (right edge %d, bottom edge %d)", width, height, w.X+w.W, w.Y+w.H)
	}

	for _, f := range w.setFields() {
		if !slices.Contains(allowed, f) {
			c.addf(path+"."+f, "is not used by %s widgets", w.Type)
		}
	}

	if s := w.Style; s != nil {
		c.color(path+".style.color", s.Color)
		c.color(path+".style.background", s.Background)
		c.color(path+".style.border", s.Border)
		if s.Radius != nil && (*s.Radius < 0 || *s.Radius > MaxRadius) {
			c.addf(path+".style.radius", "must be between 0 and %d", MaxRadius)
		}
		if s.FontSize != 0 && !slices.Contains(fontSizes, s.FontSize) {
			c.addf(path+".style.fontSize", "must be one of %v, the sizes built into the firmware", fontSizes)
		}
		if s.Align != "" && !slices.Contains(aligns, s.Align) {
			c.addf(path+".style.align", "must be one of %v", aligns)
		}
	}

	c.maxLen(path+".title", w.Title, maxTitleLen)
	c.maxLen(path+".unit", w.Unit, maxUnitLen)

	if slices.Contains(allowed, "bind") && c.required(path+".bind", w.Bind) {
		if !dataKeyRe.MatchString(w.Bind) || len(w.Bind) > maxDataKeyLen {
			c.addf(path+".bind", "%q is not a data key like cpu.temp", w.Bind)
		}
	}
	if slices.Contains(allowed, "min") {
		switch {
		case w.Min == nil || w.Max == nil:
			c.addf(path, "min and max are required for %s widgets", w.Type)
		case *w.Min >= *w.Max:
			c.addf(path, "min (%g) must be less than max (%g)", *w.Min, *w.Max)
		}
	}
	if w.Decimals != nil && (*w.Decimals < 0 || *w.Decimals > MaxDecimals) {
		c.addf(path+".decimals", "must be between 0 and %d", MaxDecimals)
	}
	if w.Points != 0 && (w.Points < MinChartPoints || w.Points > MaxChartPoints) {
		c.addf(path+".points", "must be between %d and %d", MinChartPoints, MaxChartPoints)
	}
	if len(w.Thresholds) > MaxThresholds {
		c.addf(path+".thresholds", "at most %d thresholds", MaxThresholds)
	}
	for k, t := range w.Thresholds {
		tp := fmt.Sprintf("%s.thresholds[%d]", path, k)
		if c.required(tp+".color", t.Color) {
			c.color(tp+".color", t.Color)
		}
		if k > 0 && t.At <= w.Thresholds[k-1].At {
			c.addf(tp+".at", "thresholds must go up: %g is not above %g", t.At, w.Thresholds[k-1].At)
		}
	}

	switch w.Type {
	case Label:
		c.maxLen(path+".text", w.Text, maxTextLen)
		if w.Text == "" {
			c.addf(path+".text", "is required")
		}
	case Button:
		c.maxLen(path+".text", w.Text, maxTitleLen)
		if w.Text == "" && w.Icon == "" {
			c.addf(path, "a button needs text, an icon or both")
		}
		if w.Icon != "" && !assetRe.MatchString(w.Icon) {
			c.addf(path+".icon", "%q is not an image file name like cs2.png", w.Icon)
		}
		if w.Action == nil {
			c.addf(path+".action", "is required")
		} else {
			c.action(path+".action", w.Action, pageIDs)
		}
	case Image:
		if c.required(path+".src", w.Src) && !assetRe.MatchString(w.Src) {
			c.addf(path+".src", "%q is not an image file name like logo.png", w.Src)
		}
	}
}

func (c *checker) action(path string, a *Action, pageIDs map[string]bool) {
	used := map[string]bool{
		"target": a.Target != "", "args": a.Args != "", "keys": a.Keys != "",
		"key": a.Key != "", "page": a.Page != "", "name": a.Name != "",
	}
	var fields []string
	switch a.Type {
	case Run:
		fields = []string{"target", "args"}
		if c.required(path+".target", a.Target) {
			c.maxLen(path+".target", a.Target, maxTargetLen)
		}
		c.maxLen(path+".args", a.Args, maxTargetLen)
	case Hotkey:
		fields = []string{"keys"}
		if c.required(path+".keys", a.Keys) && (!hotkeyRe.MatchString(a.Keys) || len(a.Keys) > maxHotkeyLen) {
			c.addf(path+".keys", "%q is not a key combination like ctrl+shift+m", a.Keys)
		}
	case Media:
		fields = []string{"key"}
		if c.required(path+".key", a.Key) && !slices.Contains(mediaKeys, a.Key) {
			c.addf(path+".key", "must be one of %v", mediaKeys)
		}
	case ToPage:
		fields = []string{"page"}
		if c.required(path+".page", a.Page) && !pageIDs[a.Page] {
			c.addf(path+".page", "there is no page %q", a.Page)
		}
	case Event:
		fields = []string{"name"}
		if c.required(path+".name", a.Name) && (!dataKeyRe.MatchString(a.Name) || len(a.Name) > maxDataKeyLen) {
			c.addf(path+".name", "%q is not an event name like obs.record", a.Name)
		}
	default:
		c.addf(path+".type", "unknown action type %q", a.Type)
		return
	}
	for _, f := range []string{"target", "args", "keys", "key", "page", "name"} {
		if used[f] && !slices.Contains(fields, f) {
			c.addf(path+"."+f, "is not used by %s actions", a.Type)
		}
	}
}

// setFields lists the type-specific fields that have a value.
func (w *Widget) setFields() []string {
	var f []string
	add := func(name string, set bool) {
		if set {
			f = append(f, name)
		}
	}
	add("text", w.Text != "")
	add("bind", w.Bind != "")
	add("title", w.Title != "")
	add("unit", w.Unit != "")
	add("decimals", w.Decimals != nil)
	add("min", w.Min != nil)
	add("max", w.Max != nil)
	add("thresholds", len(w.Thresholds) > 0)
	add("vertical", w.Vertical)
	add("points", w.Points != 0)
	add("icon", w.Icon != "")
	add("action", w.Action != nil)
	add("src", w.Src != "")
	add("seconds", w.Seconds)
	add("date", w.Date)
	return f
}
