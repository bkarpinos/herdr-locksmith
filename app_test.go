package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestSearchView(t *testing.T) {
	actions, err := loadConfiguredActions("")
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(actions, stubRunner{}, activeContext{workspaceID: "w1", tabID: "t1", paneID: "p1"}, "")
	m.Update(tea.WindowSizeMsg{Width: 70, Height: 16})
	typeText(m, "rename")
	view := ansi.Strip(m.View())
	for _, expected := range []string{
		"Commands  3",
		"Rename workspace",
		"workspace  ·  Rename the active workspace  ·  prefix+shift+w",
	} {
		if !strings.Contains(view, expected) {
			t.Fatalf("view does not contain %q:\n%s", expected, view)
		}
	}
}

func TestEmptyView(t *testing.T) {
	actions, _ := loadConfiguredActions("")
	m := newModel(actions, stubRunner{}, activeContext{}, "")
	m.Update(tea.WindowSizeMsg{Width: 70, Height: 16})
	typeText(m, "nothing here")
	view := ansi.Strip(m.View())
	for _, expected := range []string{"Commands  0", "No commands match “nothing here”"} {
		if !strings.Contains(view, expected) {
			t.Fatalf("view does not contain %q:\n%s", expected, view)
		}
	}
}

func TestConfirmationView(t *testing.T) {
	actions, _ := loadConfiguredActions("")
	m := newModel(actions, stubRunner{}, activeContext{workspaceID: "w1"}, "")
	m.Update(tea.WindowSizeMsg{Width: 70, Height: 16})
	typeText(m, "close workspace")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	view := ansi.Strip(m.View())
	for _, expected := range []string{"Close workspace", "close the active workspace?", "y / enter confirm   ·   n / esc cancel"} {
		if !strings.Contains(view, expected) {
			t.Fatalf("view does not contain %q:\n%s", expected, view)
		}
	}
	if strings.Contains(view, "Search commands or shortcuts…") {
		t.Fatalf("confirmation still contains search input:\n%s", view)
	}
}

func typeText(m *model, value string) {
	for _, character := range value {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{character}})
	}
}
