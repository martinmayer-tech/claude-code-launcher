package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// field is a one-line text field. It holds the text as runes and a cursor
// position. It starts no timer and queries no terminal.
type field struct {
	text []rune
	pos  int
}

var cursorStyle = lipgloss.NewStyle().Reverse(true)

// set replaces the text and puts the cursor at its end.
func (f *field) set(s string) {
	f.text = []rune(s)
	f.pos = len(f.text)
}

// value is the text of the field.
func (f field) value() string { return string(f.text) }

// insert adds s at the cursor and moves the cursor past it. It drops every
// newline and carriage return, because the field holds one line.
func (f field) insert(s string) field {
	s = strings.NewReplacer("\r", "", "\n", "").Replace(s)
	typed := []rune(s)
	text := append([]rune(nil), f.text[:f.pos]...)
	text = append(text, typed...)
	f.text = append(text, f.text[f.pos:]...)
	f.pos += len(typed)
	return f
}

// update applies one key to the field. It returns the new field.
func (f field) update(msg tea.KeyPressMsg) field {
	text := append([]rune(nil), f.text...)
	switch msg.String() {
	case "backspace", "ctrl+h":
		if f.pos > 0 {
			text = append(text[:f.pos-1], text[f.pos:]...)
			f.pos--
		}
	case "delete", "ctrl+d":
		if f.pos < len(text) {
			text = append(text[:f.pos], text[f.pos+1:]...)
		}
	case "left", "ctrl+b":
		f.pos = max(0, f.pos-1)
	case "right", "ctrl+f":
		f.pos = min(len(text), f.pos+1)
	case "home", "ctrl+a":
		f.pos = 0
	case "end", "ctrl+e":
		f.pos = len(text)
	case "ctrl+u":
		text, f.pos = text[f.pos:], 0
	case "ctrl+k":
		text = text[:f.pos]
	default:
		typed := []rune(msg.Text)
		if len(typed) == 0 || msg.Mod&(tea.ModCtrl|tea.ModAlt) != 0 {
			return f
		}
		text = append(text[:f.pos], append(typed, text[f.pos:]...)...)
		f.pos += len(typed)
	}
	f.text = text
	return f
}

// view draws the text with the cursor as a reversed cell.
func (f field) view() string {
	var b strings.Builder
	b.WriteString(string(f.text[:f.pos]))
	if f.pos < len(f.text) {
		b.WriteString(cursorStyle.Render(string(f.text[f.pos])))
		b.WriteString(string(f.text[f.pos+1:]))
	} else {
		b.WriteString(cursorStyle.Render(" "))
	}
	return b.String()
}
