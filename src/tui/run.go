package tui

import (
	"io"

	tea "github.com/charmbracelet/bubbletea"
)

// Run starts the program and returns when the human quits. With motion false
// the characters show static faces and no animation timer runs.
func Run(b Backend, in io.Reader, out io.Writer, motion bool) error {
	p := tea.NewProgram(New(b, WithMotion(motion)), tea.WithInput(in), tea.WithOutput(out), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
