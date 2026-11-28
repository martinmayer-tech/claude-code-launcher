package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// character is one member of the cast. Each frame has the same column width.
type character struct {
	frames []string
	style  lipgloss.Style
}

// pastel colours with fixed values, so the renderer never queries the terminal.
var (
	pink  = lipgloss.NewStyle().Foreground(lipgloss.Color("218"))
	lilac = lipgloss.NewStyle().Foreground(lipgloss.Color("183"))
	mint  = lipgloss.NewStyle().Foreground(lipgloss.Color("158"))
	peach = lipgloss.NewStyle().Foreground(lipgloss.Color("216"))
	faded = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

const (
	// trotSpan is the number of columns Neko trots across.
	trotSpan = 8
	// waveTicks is how many animation ticks the bye wave lasts.
	waveTicks = 4
)

// padFrames pads every frame with trailing spaces to the width of the widest.
func padFrames(frames ...string) []string {
	widest := 0
	for _, f := range frames {
		widest = max(widest, lipgloss.Width(f))
	}
	out := make([]string, len(frames))
	for i, f := range frames {
		out[i] = f + strings.Repeat(" ", widest-lipgloss.Width(f))
	}
	return out
}

// trotFrames builds Neko's lane. Frame i holds the cat after i columns.
func trotFrames() []string {
	const cat = "ฅ^•ﻌ•^ฅ"
	frames := make([]string, trotSpan+1)
	for i := range frames {
		frames[i] = strings.Repeat(" ", i) + cat + strings.Repeat(" ", trotSpan-i)
	}
	return frames
}

// Frame lists. The first frame of each is its static face.
var (
	mochiHappy = character{padFrames("(｡•ᴗ•｡)", "(｡-ᴗ-｡)"), pink}
	mochiSleep = character{padFrames("(－ω－) z", "(－ω－) zZ", "(－ω－) zZz"), lilac}
	mochiDizzy = character{padFrames("(×﹏×) ✦ ✧", "(×﹏×) ✧ ✦"), peach}
	neko       = character{trotFrames(), mint}
	hamuStore  = character{padFrames("(っ˘ω˘ς )", "(っ◕ω◕ς )", "(っ●ω●ς )"), peach}
	hamuFree   = character{padFrames("(っ●ω●ς )", "(っ◕ω◕ς )", "(っ˘ω˘ς )"), peach}
	byeWave    = character{padFrames("(｡•ᴗ•｡)ﾉ ", "(｡•ᴗ•｡)ﾉ゛", "(｡•ᴗ•｡)ﾉ ", "(｡˘ᴗ˘｡)  "), pink}
)

// frame returns the frame at step n. The step wraps around the list.
func (c character) frame(n int) string {
	return c.frames[n%len(c.frames)]
}

// render draws the frame at step n in the character's colour.
func (c character) render(n int) string {
	return c.style.Render(c.frame(n))
}

// cast lists every character, for tests and for the width column.
func cast() []character {
	return []character{mochiHappy, mochiSleep, mochiDizzy, neko, hamuStore, hamuFree, byeWave}
}

// columnWidth is the width of the character column before a session name.
func columnWidth() int {
	w := 0
	for _, c := range []character{mochiHappy, mochiSleep, mochiDizzy, byeWave} {
		w = max(w, lipgloss.Width(c.frames[0]))
	}
	return w
}

// sessionCharacter picks the character for a session status.
func sessionCharacter(status string) character {
	switch status {
	case "running":
		return mochiHappy
	case "exited":
		return mochiSleep
	default:
		return mochiDizzy
	}
}
