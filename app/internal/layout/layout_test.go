package layout

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

var (
	schemaPath  = filepath.Join("..", "..", "..", "schema", "layout.schema.json")
	examplePath = filepath.Join("..", "..", "..", "schema", "examples", "default.json")
)

func readExample(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(examplePath)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func compileSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	s, err := jsonschema.NewCompiler().Compile(schemaPath)
	if err != nil {
		t.Fatalf("schema does not compile: %v", err)
	}
	return s
}

func schemaAccepts(t *testing.T, s *jsonschema.Schema, doc []byte) error {
	t.Helper()
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	return s.Validate(inst)
}

func TestExampleIsValid(t *testing.T) {
	doc := readExample(t)
	if err := schemaAccepts(t, compileSchema(t), doc); err != nil {
		t.Fatalf("schema rejects the example: %v", err)
	}
	l, err := Parse(doc)
	if err != nil {
		t.Fatalf("Parse rejects the example: %v", err)
	}
	if got := len(l.Pages); got != 2 {
		t.Fatalf("pages = %d, want 2", got)
	}
	if w, ok := l.Widget("cs2"); !ok || w.Action == nil || w.Action.Type != Run {
		t.Fatalf("widget cs2 not found or has no run action: %+v", w)
	}
}

func TestBindings(t *testing.T) {
	l, err := Parse(readExample(t))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(l.Bindings(), ",")
	want := "cpu.temp,gpu.temp,cpu.clock,gpu.clock,gpu.load,fan.cpu.rpm,fan.gpu.rpm,battery.mouse,battery.headset"
	if got != want {
		t.Fatalf("Bindings() = %s\nwant          %s", got, want)
	}
}

// A saved layout must parse back to the same thing, so the editor never loses data.
func TestMarshalRoundTrip(t *testing.T) {
	l, err := Parse(readExample(t))
	if err != nil {
		t.Fatal(err)
	}
	out, err := l.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	l2, err := Parse(out)
	if err != nil {
		t.Fatalf("re-parse: %v", err)
	}
	out2, _ := l2.Marshal()
	if !bytes.Equal(out, out2) {
		t.Fatal("marshal is not stable across a round trip")
	}
	if err := schemaAccepts(t, compileSchema(t), out); err != nil {
		t.Fatalf("schema rejects the saved layout: %v", err)
	}
}

func TestScreenSizeDefault(t *testing.T) {
	l := &Layout{}
	if w, h := l.ScreenSize(); w != DefaultWidth || h != DefaultHeight {
		t.Fatalf("ScreenSize() = %dx%d", w, h)
	}
}

// Each case breaks the example in one way. Parse must reject every case.
// schemaRejects says whether the JSON Schema catches it too: rules about
// structure live in both, rules that look across the document (unique ids,
// fitting on the screen, links between pages, ordering) only in Go.
func TestInvalidLayouts(t *testing.T) {
	type doc = map[string]any
	page := func(d doc, i int) doc { return d["pages"].([]any)[i].(doc) }
	widget := func(d doc, p, w int) doc { return page(d, p)["widgets"].([]any)[w].(doc) }

	cases := []struct {
		name          string
		mutate        func(d doc)
		wantInError   string
		schemaRejects bool
	}{
		{"wrong version", func(d doc) { d["version"] = 2 }, "version", true},
		{"no pages", func(d doc) { d["pages"] = []any{} }, "at least one page", true},
		{"unknown top-level field", func(d doc) { d["colour"] = "#000000" }, "unknown field", true},
		{"bad theme colour", func(d doc) { d["theme"].(doc)["accent"] = "blue" }, "theme.accent", true},
		{"bad page id", func(d doc) { page(d, 0)["id"] = "1stats" }, "pages[0].id", true},
		{"unknown widget type", func(d doc) { widget(d, 0, 0)["type"] = "gauge" }, "unknown widget type", true},
		{"arc without bind", func(d doc) { delete(widget(d, 0, 0), "bind") }, "bind: is required", true},
		{"arc without max", func(d doc) { delete(widget(d, 0, 0), "max") }, "min and max are required", true},
		{"bad data key", func(d doc) { widget(d, 0, 0)["bind"] = "CPU Temp" }, "not a data key", true},
		{"field from another type", func(d doc) { widget(d, 1, 0)["min"] = 0 }, "min: is not used by button", true},
		{"unknown widget field", func(d doc) { widget(d, 0, 0)["colour"] = "#FFFFFF" }, "unknown field", true},
		{"font size not in firmware", func(d doc) { widget(d, 0, 9)["style"].(doc)["fontSize"] = 20 }, "fontSize", true},
		{"button without action", func(d doc) { delete(widget(d, 1, 0), "action") }, "action: is required", true},
		{"button without text or icon", func(d doc) { delete(widget(d, 1, 0), "text") }, "needs text, an icon or both", true},
		{"run without target", func(d doc) { widget(d, 1, 0)["action"] = doc{"type": "run"} }, "target: is required", true},
		{"unknown action type", func(d doc) { widget(d, 1, 0)["action"] = doc{"type": "shell"} }, "unknown action type", true},
		{"action field from another type", func(d doc) { widget(d, 1, 0)["action"].(doc)["keys"] = "ctrl+c" }, "keys: is not used by run", true},
		{"bad media key", func(d doc) { widget(d, 1, 3)["action"].(doc)["key"] = "stop" }, "action.key", true},
		{"bad hotkey", func(d doc) { widget(d, 1, 6)["action"].(doc)["keys"] = "Ctrl + M" }, "key combination", true},
		{"chart points too low", func(d doc) {
			w := widget(d, 0, 4)
			w["type"], w["points"] = "chart", 5
			delete(w, "vertical")
		}, "points", true},
		{"too many thresholds", func(d doc) {
			th := []any{}
			for _, at := range []float64{10, 20, 30, 40, 50} {
				th = append(th, doc{"at": at, "color": "#FFFFFF"})
			}
			widget(d, 0, 0)["thresholds"] = th
		}, "at most 4 thresholds", true},

		{"duplicate page id", func(d doc) { page(d, 1)["id"] = "stats" }, "page id \"stats\" is used twice", false},
		{"duplicate widget id across pages", func(d doc) { widget(d, 1, 0)["id"] = "cpuTemp" }, "already used at pages[0].widgets[0]", false},
		{"widget off screen", func(d doc) { widget(d, 0, 0)["x"] = 400 }, "does not fit on the 480x480 screen", false},
		{"widget off a custom screen", func(d doc) { d["screen"] = doc{"width": 320, "height": 480} }, "does not fit on the 320x480 screen", false},
		{"min not below max", func(d doc) { widget(d, 0, 0)["min"] = 100 }, "must be less than max", false},
		{"thresholds out of order", func(d doc) {
			widget(d, 0, 0)["thresholds"] = []any{doc{"at": 90, "color": "#FF4D4F"}, doc{"at": 75, "color": "#FFB020"}}
		}, "thresholds must go up", false},
		{"link to a missing page", func(d doc) { widget(d, 1, 8)["action"].(doc)["page"] = "settings" }, "there is no page \"settings\"", false},
	}

	s := compileSchema(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var d doc
			if err := json.Unmarshal(readExample(t), &d); err != nil {
				t.Fatal(err)
			}
			tc.mutate(d)
			b, err := json.Marshal(d)
			if err != nil {
				t.Fatal(err)
			}

			_, err = Parse(b)
			if err == nil {
				t.Fatalf("Parse accepted a broken layout")
			}
			if !strings.Contains(err.Error(), tc.wantInError) {
				t.Fatalf("error does not mention %q:\n%v", tc.wantInError, err)
			}

			schemaErr := schemaAccepts(t, s, b)
			if tc.schemaRejects && schemaErr == nil {
				t.Fatalf("schema accepted it, but this rule belongs in the schema too")
			}
			if !tc.schemaRejects && schemaErr != nil {
				t.Fatalf("schema rejected it, update the test or docs/layout.md: %v", schemaErr)
			}
		})
	}
}

func TestValidationErrorListsEveryProblem(t *testing.T) {
	l := &Layout{
		Version: 1,
		Pages: []Page{{ID: "main", Widgets: []Widget{
			{ID: "a", Type: Label, X: 0, Y: 0, W: 10, H: 10},
			{ID: "a", Type: Label, X: 470, Y: 0, W: 20, H: 10, Text: "x"},
		}}},
	}
	err := l.Validate()
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("want *ValidationError, got %v", err)
	}
	if len(ve.Problems) != 3 {
		t.Fatalf("want 3 problems (missing text, duplicate id, off screen), got %d:\n%v", len(ve.Problems), err)
	}
}
