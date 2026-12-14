package main

import (
	"context"
	"path/filepath"
	"sync/atomic"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/Timurga/squaredeck/app/internal/device"
	"github.com/Timurga/squaredeck/app/internal/editor"
	"github.com/Timurga/squaredeck/app/internal/layout"
)

// App holds the methods the editor window calls (frontend/src/lib/backend.ts).
// The work happens in internal/editor; this file adds the native dialogs.
type App struct {
	ctx    context.Context
	sender *editor.Sender
	dirty  atomic.Bool
}

// FileResult is a layout file the user opened.
type FileResult struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func NewApp() *App {
	return &App{sender: editor.NewSender()}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// beforeClose asks before closing the window with unsaved changes.
func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	if !a.dirty.Load() {
		return false
	}
	answer, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Type:          runtime.QuestionDialog,
		Title:         "Unsaved changes",
		Message:       "The layout has unsaved changes. Close anyway?",
		Buttons:       []string{"Yes", "No"},
		DefaultButton: "No",
	})
	return err == nil && answer != "Yes"
}

var jsonFilter = []runtime.FileFilter{{DisplayName: "Layout (*.json)", Pattern: "*.json"}}

// Validate lists every problem in a layout; empty when it is valid.
func (a *App) Validate(doc string) []layout.Problem {
	return editor.Validate(doc)
}

// SetDirty tells the app whether the editor has unsaved changes.
func (a *App) SetDirty(dirty bool) {
	a.dirty.Store(dirty)
}

// OpenLayout asks for a layout file and reads it. It returns nil if the user cancels.
func (a *App) OpenLayout() (*FileResult, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Open layout",
		Filters: jsonFilter,
	})
	if err != nil || path == "" {
		return nil, err
	}
	content, err := editor.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return &FileResult{Path: path, Content: content}, nil
}

// SaveLayout writes the layout to path, asking for a path first when it is
// empty. It returns the path used, or "" if the user cancels.
func (a *App) SaveLayout(path, content string) (string, error) {
	if path == "" {
		var err error
		path, err = runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
			Title:           "Save layout",
			DefaultFilename: "layout.json",
			Filters:         jsonFilter,
		})
		if err != nil || path == "" {
			return "", err
		}
		if filepath.Ext(path) == "" {
			path += ".json"
		}
	}
	if err := editor.WriteFile(path, content); err != nil {
		return "", err
	}
	return path, nil
}

// ListPorts lists serial ports, likely screens first.
func (a *App) ListPorts() ([]device.Port, error) {
	return device.ListPorts()
}

// SendLayout sends the layout to the screen on port.
func (a *App) SendLayout(port, content string) (device.Info, error) {
	return a.sender.Send(port, content)
}
