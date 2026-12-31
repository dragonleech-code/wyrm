package tui

import (
	"strings"
	"testing"

	"github.com/jskoll/wyrm/internal/config"
	"github.com/jskoll/wyrm/internal/sessions"
	"github.com/jskoll/wyrm/internal/tmux"
)

func TestWithStartFocus(t *testing.T) {
	tests := []struct {
		name     string
		override string
		setting  string
		compact  bool
		want     panel
		wantErr  string
	}{
		{name: "default", want: panelSessions},
		{name: "flag", override: "windows", want: panelWindows},
		{name: "setting", setting: "panes", want: panelPanes},
		{name: "flag beats setting", override: "projects", setting: "windows", want: panelProjects},
		{name: "picker setting", setting: "windows", compact: true, want: panelWindows},
		{name: "picker skips a setting for a hidden panel", setting: "panes", compact: true, want: panelSessions},
		{name: "picker rejects a flag for a hidden panel", override: "panes", compact: true, wantErr: "sessions, windows"},
		{name: "unknown flag", override: "bogus", wantErr: `unknown panel "bogus"`},
		{name: "unknown setting", setting: "bogus", wantErr: "tui.focus"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(nopRunner(), &config.Settings{TUI: config.TUI{Focus: tt.setting}})
			m.compact = tt.compact
			got, err := m.withStartFocus(tt.override)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.focus != tt.want {
				t.Errorf("focus = %v, want %v", got.focus, tt.want)
			}
		})
	}
}

func TestWithStartFocusNilSettings(t *testing.T) {
	m, err := New(nopRunner(), nil).withStartFocus("")
	if err != nil || m.focus != panelSessions {
		t.Errorf("focus = %v, err = %v, want sessions and no error", m.focus, err)
	}
}

// Starting on Windows must still land on the active window once the first
// load arrives, exactly as tabbing there would.
func TestStartOnWindowsSelectsActiveWindow(t *testing.T) {
	m, err := New(nopRunner(), nil).withStartFocus("windows")
	if err != nil {
		t.Fatal(err)
	}
	next, _ := m.Update(sessionsMsg{sessions: []sessions.Session{{ID: "$1", Name: "alpha"}}})
	next, _ = next.Update(windowsMsg{sessionID: "$1", windows: []tmux.WindowInfo{
		{Index: 0, ID: "@1", Name: "code"},
		{Index: 1, ID: "@2", Name: "server", Active: true},
	}})
	got := next.(Model)
	if w, ok := got.currentWindow(); got.focus != panelWindows || !ok || w.ID != "@2" {
		t.Errorf("focus = %v, window = %+v, want the active window @2 focused", got.focus, w)
	}
}
