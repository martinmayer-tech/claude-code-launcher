package tui

import (
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// promptKind says which one-line prompt is open.
type promptKind int

const (
	promptNone promptKind = iota
	// promptPath asks for the folder of a new project.
	promptPath
	// promptName asks for the name of a new project.
	promptName
	// promptRename asks for the new name of a project.
	promptRename
	// promptFilter reads the filter text as the human types.
	promptFilter
)

// startPrompt opens a prompt with its text field set to value.
func (m *Model) startPrompt(k promptKind, value string) {
	m.prompt = k
	m.promptNote = ""
	m.input.set(value)
}

// closePrompt closes the prompt and drops its text.
func (m *Model) closePrompt() {
	m.prompt = promptNone
	m.promptNote = ""
	m.input.set("")
}

// promptLabel is the text before the field.
func (m Model) promptLabel() string {
	switch m.prompt {
	case promptPath:
		return "add project, folder path"
	case promptName:
		return "add project, name"
	case promptRename:
		return "rename " + m.renameFrom + " to"
	case promptFilter:
		return "filter"
	}
	return ""
}

// onPromptKey sends a key to the open prompt. enter submits, esc cancels, and
// every other key edits the field.
func (m Model) onPromptKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		if m.prompt == promptFilter {
			m.filter = ""
			m.selectProject()
		}
		m.closePrompt()
		return m, nil
	case "enter":
		return m.submitPrompt()
	case "ctrl+v":
		b := m.backend
		return m, func() tea.Msg {
			text, err := b.Paste()
			return pasteReadMsg{text: text, err: err}
		}
	}
	m.input = m.input.update(msg)
	m.afterEdit()
	return m, nil
}

// afterEdit applies the field text to the list when the filter prompt is open.
func (m *Model) afterEdit() {
	if m.prompt == promptFilter {
		m.filter = m.input.value()
		m.projectCursor, m.sessionCursor = 0, 0
	}
}

// pasteText inserts pasted text into the open prompt. With no prompt open it
// does nothing.
func (m Model) pasteText(text string) Model {
	if m.prompt == promptNone {
		return m
	}
	m.input = m.input.insert(text)
	m.afterEdit()
	return m
}

// submitPrompt acts on the text of the open prompt.
func (m Model) submitPrompt() (tea.Model, tea.Cmd) {
	text := strings.TrimSpace(m.input.value())
	b := m.backend
	switch m.prompt {
	case promptPath:
		if text == "" {
			m.closePrompt()
			m.status = "error: enter a folder path"
			return m, nil
		}
		m.addPath = text
		name, err := b.DefaultName(text)
		if err != nil {
			m.startPrompt(promptName, "")
			m.status = "error: " + err.Error()
			m.promptNote = m.status
			return m, nil
		}
		m.startPrompt(promptName, name)
		return m, nil
	case promptName:
		path := m.addPath
		m.closePrompt()
		return m, m.addAct(path, text)
	case promptRename:
		from := m.renameFrom
		m.closePrompt()
		return m, m.projectAct(func() (string, error) { return b.RenameProject(from, text) }, text)
	}
	m.closePrompt()
	return m, nil
}

// projectAct runs a project action and reports it as a projectResultMsg.
func (m Model) projectAct(f func() (string, error), selectName string) tea.Cmd {
	return func() tea.Msg {
		text, err := f()
		return projectResultMsg{text: text, err: err, selectName: selectName}
	}
}

// trustOffer holds an add that failed on trust, so a second enter can open
// Claude Code in the folder and finish it.
type trustOffer struct{ path, name string }

// addAct runs an add. A folder that Claude Code does not trust turns the
// result into an offer to open Claude Code there.
func (m Model) addAct(path, name string) tea.Cmd {
	b := m.backend
	return func() tea.Msg {
		text, err := b.AddProject(path, name)
		msg := projectResultMsg{text: text, err: err, selectName: name}
		if errors.Is(err, ErrNotTrusted) {
			msg.offer = &trustOffer{path: path, name: name}
		}
		return msg
	}
}

func (m Model) onRemoveKey() (tea.Model, tea.Cmd) {
	p, ok := m.current()
	if !ok {
		m.status = noProject
		return m, nil
	}
	m.confirmRemove = p.Name
	m.status = "remove " + p.Name + "? y confirms, any other key cancels. Its sessions keep running."
	return m, nil
}

func (m Model) onRenameKey() (tea.Model, tea.Cmd) {
	p, ok := m.current()
	if !ok {
		m.status = noProject
		return m, nil
	}
	m.renameFrom = p.Name
	m.startPrompt(promptRename, p.Name)
	return m, nil
}

func (m Model) onRemoteKey() (tea.Model, tea.Cmd) {
	p, ok := m.current()
	if !ok {
		m.status = noProject
		return m, nil
	}
	b := m.backend
	return m, m.projectAct(func() (string, error) { return b.SetRemoteControl(p.Name, !p.RemoteControl) }, p.Name)
}
