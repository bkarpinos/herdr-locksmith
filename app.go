package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type mode int

const (
	modeSearch mode = iota
	modeInput
	modeConfirm
)

var (
	accentColor   = lipgloss.Color("#5cc8c8")
	mutedColor    = lipgloss.Color("#777f82")
	primaryColor  = lipgloss.Color("#f2f4f4")
	selectedColor = lipgloss.Color("#183536")
	inputColor    = lipgloss.Color("#151a1b")

	primaryStyle  = lipgloss.NewStyle().Foreground(primaryColor)
	boldStyle     = primaryStyle.Bold(true)
	mutedStyle    = lipgloss.NewStyle().Foreground(mutedColor)
	accentStyle   = lipgloss.NewStyle().Foreground(accentColor)
	selectedStyle = primaryStyle.Background(selectedColor)
)

type actionResultMsg struct {
	err error
}

type model struct {
	actions           []action
	filtered          []action
	selected          int
	offset            int
	mode              mode
	input             textinput.Model
	pending           *action
	queryBeforeAction string
	status            string
	busy              bool
	width             int
	height            int
	runner            herdrRunner
	active            activeContext
}

func newModel(actions []action, runner herdrRunner, active activeContext, warning string) *model {
	input := textinput.New()
	input.Placeholder = "Search commands or shortcuts…"
	input.CharLimit = 256
	input.Prompt = "› "
	input.PromptStyle = accentStyle
	input.TextStyle = primaryStyle
	input.PlaceholderStyle = mutedStyle
	input.Cursor.Style = lipgloss.NewStyle().Foreground(accentColor)
	input.Focus()
	return &model{
		actions: actions, filtered: append([]action(nil), actions...), input: input,
		status: warning, runner: runner, active: active,
	}
}

func (m *model) Init() tea.Cmd {
	return textinput.Blink
}

func (m *model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := message.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.input.Width = max(1, msg.Width-4)
		m.ensureVisible()
		return m, nil
	case actionResultMsg:
		m.busy = false
		if msg.err == nil {
			return m, tea.Quit
		}
		m.status = msg.err.Error()
		m.returnToSearch(true)
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	if m.mode == modeSearch || m.mode == modeInput {
		var command tea.Cmd
		m.input, command = m.input.Update(message)
		return m, command
	}
	return m, nil
}

func (m *model) handleKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	keyName := key.String()
	if keyName == "ctrl+c" {
		return m, tea.Quit
	}
	if m.busy {
		return m, nil
	}

	if m.mode == modeConfirm {
		switch strings.ToLower(keyName) {
		case "esc", "n":
			m.returnToSearch(false)
			return m, nil
		case "enter", "y":
			return m, m.executePending("")
		default:
			return m, nil
		}
	}

	if keyName == "esc" {
		if m.mode == modeInput {
			m.returnToSearch(false)
			return m, nil
		}
		if m.input.Value() != "" {
			m.input.SetValue("")
			m.status = ""
			m.updateResults()
			return m, nil
		}
		return m, tea.Quit
	}

	if m.mode == modeInput {
		if keyName == "enter" {
			return m, m.executePending(m.input.Value())
		}
		return m.updateInput(key)
	}

	switch keyName {
	case "enter":
		return m, m.beginSelected()
	case "up", "ctrl+p":
		m.status = ""
		m.moveSelection(-1)
		return m, nil
	case "down", "ctrl+n":
		m.status = ""
		m.moveSelection(1)
		return m, nil
	default:
		return m.updateInput(key)
	}
}

func (m *model) updateInput(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	before := m.input.Value()
	var command tea.Cmd
	m.input, command = m.input.Update(key)
	if m.mode == modeSearch && before != m.input.Value() {
		m.status = ""
		m.updateResults()
	}
	return m, command
}

func (m *model) updateResults() {
	m.filtered = filterActions(m.actions, m.input.Value())
	m.selected = 0
	m.offset = 0
}

func (m *model) moveSelection(delta int) {
	if len(m.filtered) == 0 {
		return
	}
	m.selected = (m.selected + delta + len(m.filtered)) % len(m.filtered)
	m.ensureVisible()
}

func (m *model) beginSelected() tea.Cmd {
	if len(m.filtered) == 0 || m.selected >= len(m.filtered) {
		return nil
	}
	selected := m.filtered[m.selected]
	if reason := missingContext(selected, m.active); reason != "" {
		m.status = fmt.Sprintf("%s: %s", selected.title, reason)
		return nil
	}
	m.pending = &selected
	if selected.inputMode == inputNone {
		return m.executePending("")
	}

	m.queryBeforeAction = m.input.Value()
	m.status = ""
	if selected.inputMode == inputText {
		m.mode = modeInput
		m.input.SetValue("")
		m.input.Placeholder = selected.prompt
		m.input.Focus()
	} else {
		m.mode = modeConfirm
		m.input.Blur()
	}
	return nil
}

func (m *model) executePending(input string) tea.Cmd {
	if m.pending == nil || m.busy {
		return nil
	}
	selected := *m.pending
	if selected.operation != "custom-command" {
		args, err := commandArgs(selected, m.active, input)
		if err != nil {
			m.status = err.Error()
			if m.mode == modeInput && strings.HasSuffix(m.status, "cannot be empty") {
				return nil
			}
			m.returnToSearch(true)
			return nil
		}
		m.busy = true
		m.status = "running..."
		return func() tea.Msg {
			_, err := m.runner.run(args...)
			return actionResultMsg{err: err}
		}
	}

	if selected.commandType == "plugin_action" {
		m.busy = true
		m.status = "running..."
		return func() tea.Msg {
			_, err := m.runner.run("plugin", "action", "invoke", selected.command)
			return actionResultMsg{err: err}
		}
	}
	if selected.command == "" {
		m.status = "custom command is empty"
		m.returnToSearch(true)
		return nil
	}

	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	command := exec.Command(shell, "-lc", selected.command)
	if selected.commandType == "shell" {
		m.busy = true
		m.status = "running..."
		return func() tea.Msg {
			if err := command.Start(); err != nil {
				return actionResultMsg{err: err}
			}
			return actionResultMsg{err: command.Process.Release()}
		}
	}
	if selected.commandType != "popup" && selected.commandType != "pane" {
		m.status = fmt.Sprintf("unsupported custom command type: %s", selected.commandType)
		if selected.commandType == "" {
			m.status = "unsupported custom command type: missing"
		}
		m.returnToSearch(true)
		return nil
	}

	m.busy = true
	m.status = "running..."
	return tea.ExecProcess(command, func(err error) tea.Msg {
		if err != nil {
			return actionResultMsg{err: fmt.Errorf("custom command exited with %d", exitCode(err))}
		}
		return actionResultMsg{}
	})
}

func (m *model) returnToSearch(preserveStatus bool) {
	if !preserveStatus {
		m.status = ""
	}
	m.mode = modeSearch
	m.pending = nil
	m.input.Placeholder = "Search commands or shortcuts…"
	m.input.SetValue(m.queryBeforeAction)
	m.queryBeforeAction = ""
	m.input.Focus()
	m.updateResults()
}

func (m *model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	innerWidth := max(1, m.width-2)
	innerHeight := max(1, m.height-2)
	content := m.searchView(innerWidth, innerHeight)
	if m.mode != modeSearch {
		content = m.actionView(innerWidth, innerHeight)
	}
	return lipgloss.NewStyle().Padding(1).Width(innerWidth).Height(innerHeight).Render(content)
}

func (m *model) searchView(width, height int) string {
	listHeight := max(1, height-8)
	m.ensureVisibleForHeight(listHeight)
	lines := []string{
		boldStyle.Render("Commands") + "  " + mutedStyle.Render(fmt.Sprintf("%d", len(m.filtered))),
		"",
		lipgloss.NewStyle().Background(inputColor).Width(width).Render(m.input.View()),
		"",
		m.listView(width, listHeight),
		"",
		m.detailView(),
		"",
		mutedStyle.Render(m.footerText()),
	}
	return strings.Join(lines, "\n")
}

func (m *model) actionView(width, height int) string {
	selected := action{}
	if m.pending != nil {
		selected = *m.pending
	}
	message := selected.description
	input := ""
	if m.mode == modeConfirm {
		message = selected.prompt
	} else {
		if strings.HasSuffix(m.status, "cannot be empty") {
			message = m.status
		}
		input = "\n" + lipgloss.NewStyle().Background(inputColor).Width(width).Render(m.input.View())
	}
	usedHeight := 5
	if m.mode == modeInput {
		usedHeight++
	}
	spacer := strings.Repeat("\n", max(1, height-usedHeight))
	return boldStyle.Render(selected.title) + "\n\n" + mutedStyle.Render(message) + input + spacer + mutedStyle.Render(m.footerText())
}

func (m *model) listView(width, height int) string {
	if len(m.filtered) == 0 {
		message := "No commands available"
		if query := strings.TrimSpace(m.input.Value()); query != "" {
			message = fmt.Sprintf("No commands match “%s”", query)
		}
		return mutedStyle.Render(message) + strings.Repeat("\n", max(0, height-1))
	}

	end := min(len(m.filtered), m.offset+height)
	rows := make([]string, 0, height)
	for index := m.offset; index < end; index++ {
		prefix := "  "
		style := primaryStyle
		if index == m.selected {
			prefix = accentStyle.Render("› ")
			style = selectedStyle
		}
		rows = append(rows, style.Width(width).Render(prefix+m.filtered[index].title))
	}
	for len(rows) < height {
		rows = append(rows, "")
	}
	return strings.Join(rows, "\n")
}

func (m *model) detailView() string {
	if len(m.filtered) == 0 || m.selected >= len(m.filtered) {
		return ""
	}
	selected := m.filtered[m.selected]
	description := ""
	if selected.description != "" {
		description = "  ·  " + selected.description
	}
	binding := selected.binding
	if binding == "" {
		binding = "unbound"
	}
	return accentStyle.Render(selected.category) + mutedStyle.Render(description+"  ·  "+binding)
}

func (m *model) footerText() string {
	if m.mode == modeInput && strings.HasSuffix(m.status, "cannot be empty") {
		return "enter run   ·   esc back"
	}
	if m.status != "" {
		return m.status
	}
	switch m.mode {
	case modeConfirm:
		return "y / enter confirm   ·   n / esc cancel"
	case modeInput:
		return "enter run   ·   esc back"
	default:
		return "↑↓ move   ·   enter run   ·   esc close"
	}
}

func (m *model) ensureVisible() {
	m.ensureVisibleForHeight(max(1, m.height-10))
}

func (m *model) ensureVisibleForHeight(height int) {
	if m.selected < m.offset {
		m.offset = m.selected
	}
	if m.selected >= m.offset+height {
		m.offset = m.selected - height + 1
	}
	maxOffset := max(0, len(m.filtered)-height)
	if m.offset > maxOffset {
		m.offset = maxOffset
	}
}

func runPalette(actions []action, runner herdrRunner, active activeContext, warning string) error {
	program := tea.NewProgram(newModel(actions, runner, active, warning), tea.WithAltScreen())
	_, err := program.Run()
	return err
}
