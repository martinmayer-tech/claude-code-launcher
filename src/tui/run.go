package tui

import (
	"io"

	tea "charm.land/bubbletea/v2"
)

// Run starts the program and returns when the human quits. With motion false
// the characters show static faces and no animation timer runs. The version
// goes into the header.
func Run(b Backend, in io.Reader, out io.Writer, motion bool, version string) error {
	p := tea.NewProgram(New(b, WithMotion(motion), WithVersion(version)), tea.WithInput(in), tea.WithOutput(out))
	_, err := p.Run()
	return err
}
