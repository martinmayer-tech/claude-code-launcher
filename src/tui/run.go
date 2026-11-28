package tui

import (
	"io"

	tea "github.com/charmbracelet/bubbletea"
)

// Run starts the program and returns when the human quits.
func Run(b Backend, in io.Reader, out io.Writer) error {
	p := tea.NewProgram(New(b), tea.WithInput(in), tea.WithOutput(out), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
