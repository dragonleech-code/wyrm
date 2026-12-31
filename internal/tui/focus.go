package tui

// Which panel has focus at startup: the -focus flag, then tui.focus in the
// settings file, then Sessions.

import (
	"fmt"
	"strings"
)

// focusName is how a panel is spelled in -focus and tui.focus.
func (p panel) focusName() string {
	return strings.ToLower(p.spec().title)
}

// parseFocus resolves name to one of panels.
func parseFocus(name string, panels []panel) (panel, error) {
	names := make([]string, len(panels))
	for i, p := range panels {
		names[i] = p.focusName()
		if names[i] == name {
			return p, nil
		}
	}
	return noPanel, fmt.Errorf("unknown panel %q (use one of: %s)", name, strings.Join(names, ", "))
}

// CheckFocus reports whether name is a panel `wyrm tui` can start on. Empty
// means "not set" and is always valid.
func CheckFocus(name string) error {
	return checkFocus(name, allPanels)
}

// CheckPickerFocus is CheckFocus for the panels `wyrm pick` shows.
func CheckPickerFocus(name string) error {
	return checkFocus(name, compactPanels)
}

func checkFocus(name string, panels []panel) error {
	if name == "" {
		return nil
	}
	_, err := parseFocus(name, panels)
	return err
}

// withStartFocus applies the startup focus. override is the -focus flag and
// wins over the setting. The setting is shared by both UIs, so one naming a
// panel this model doesn't show leaves the default alone instead of failing.
func (m Model) withStartFocus(override string) (Model, error) {
	if override != "" {
		p, err := parseFocus(override, m.panels())
		if err != nil {
			return m, err
		}
		m.focus = p
		return m, nil
	}
	configured := m.settings.TUIFocus()
	if configured == "" {
		return m, nil
	}
	p, err := parseFocus(configured, allPanels)
	if err != nil {
		return m, fmt.Errorf("tui.focus: %w", err)
	}
	if m.panelIndex(p) >= 0 {
		m.focus = p
	}
	return m, nil
}
