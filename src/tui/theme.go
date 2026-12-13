package tui

import (
	"image/color"
	"regexp"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

// tone is one colour with a value for a dark terminal and a value for a light
// one. The values are fixed 256-colour numbers, so building a style never
// queries the terminal.
type tone struct{ dark, light string }

// The palette. Every colour of the TUI lives here.
var (
	accent    = tone{"141", "91"}
	muted     = tone{"244", "245"}
	statusTxt = tone{"221", "130"}
	barBg     = tone{"236", "254"}
	badgeOK   = tone{"78", "34"}
	badgeWarn = tone{"214", "166"}
	badgeOff  = tone{"245", "250"}
	badgeText = tone{"16", "231"}

	// Pastel character colours.
	pink  = tone{"218", "162"}
	lilac = tone{"183", "97"}
	mint  = tone{"158", "29"}
	peach = tone{"216", "166"}
	faded = tone{"8", "247"}
)

// palette lists every tone by name.
func palette() map[string]tone {
	return map[string]tone{
		"accent": accent, "muted": muted, "status": statusTxt, "bar": barBg,
		"badge-ok": badgeOK, "badge-warn": badgeWarn, "badge-off": badgeOff, "badge-text": badgeText,
		"pink": pink, "lilac": lilac, "mint": mint, "peach": peach, "faded": faded,
	}
}

// colour picks the value for a variant.
func (t tone) colour(dark bool) color.Color {
	if dark {
		return lipgloss.Color(t.dark)
	}
	return lipgloss.Color(t.light)
}

// theme is the set of styles of one variant.
type theme struct {
	dark  bool
	plain bool

	title  lipgloss.Style
	dim    lipgloss.Style
	status lipgloss.Style
	bar    lipgloss.Style
	// borderOn and borderOff are the border colours of the focused and the
	// other box.
	borderOn  color.Color
	borderOff color.Color
}

// newTheme builds the styles for a dark or a light terminal. In plain mode the
// bar draws in reverse video, because the screen drops every colour.
func newTheme(dark, plain bool) theme {
	th := theme{
		dark:      dark,
		plain:     plain,
		title:     lipgloss.NewStyle().Bold(true).Foreground(accent.colour(dark)),
		dim:       lipgloss.NewStyle().Foreground(muted.colour(dark)),
		status:    lipgloss.NewStyle().Foreground(statusTxt.colour(dark)),
		bar:       lipgloss.NewStyle().Bold(true).Background(barBg.colour(dark)),
		borderOn:  accent.colour(dark),
		borderOff: muted.colour(dark),
	}
	if plain {
		th.bar = lipgloss.NewStyle().Bold(true).Reverse(true)
	}
	return th
}

// tone returns the style of a tone in this variant.
func (th theme) tone(t tone) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(t.colour(th.dark))
}

// box draws a rounded box. The border takes the accent colour while the box
// has focus and the muted colour otherwise.
func (th theme) box(focused bool) lipgloss.Style {
	c := th.borderOff
	if focused {
		c = th.borderOn
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(c).Padding(0, 1)
}

// badge draws label on the colour of status with one space on each side.
func (th theme) badge(status, label string) string {
	var bg tone
	switch status {
	case "running":
		bg = badgeOK
	case "waiting":
		bg = badgeWarn
	case "exited":
		bg = badgeOff
	default:
		return th.dim.Render(" " + label + " ")
	}
	return lipgloss.NewStyle().Foreground(badgeText.colour(th.dark)).Background(bg.colour(th.dark)).Render(" " + label + " ")
}

// selected draws a row as a bar of width w. A face or a badge ends its colour
// with a reset code, so the bar sets its style again after each reset.
func (th theme) selected(text string, w int) string {
	text += strings.Repeat(" ", max(0, w-lipgloss.Width(text)))
	const mark = "\x00"
	open, _, _ := strings.Cut(th.bar.Render(mark), mark)
	return open + strings.ReplaceAll(text, "\x1b[m", "\x1b[m"+open) + "\x1b[m"
}

// sgr matches one style sequence.
var sgr = regexp.MustCompile(`\x1b\[([0-9;:]*)m`)

// stripColour removes every colour code from s and keeps bold, reverse, and
// the other attributes.
func stripColour(s string) string {
	return sgr.ReplaceAllStringFunc(s, func(seq string) string {
		params := sgr.FindStringSubmatch(seq)[1]
		if params == "" {
			return seq
		}
		var keep []string
		parts := strings.Split(params, ";")
		for i := 0; i < len(parts); i++ {
			p := parts[i]
			n, err := strconv.Atoi(strings.SplitN(p, ":", 2)[0])
			switch {
			case err != nil:
				keep = append(keep, p)
			case n == 38 || n == 48 || n == 58:
				if strings.Contains(p, ":") {
					continue
				}
				if i+1 < len(parts) && parts[i+1] == "5" {
					i += 2
				} else if i+1 < len(parts) && parts[i+1] == "2" {
					i += 4
				}
			case isColourParam(n):
			default:
				keep = append(keep, p)
			}
		}
		if len(keep) == 0 {
			return ""
		}
		return "\x1b[" + strings.Join(keep, ";") + "m"
	})
}

// isColourParam reports whether n sets or resets a foreground or background.
func isColourParam(n int) bool {
	return (n >= 30 && n <= 39) || (n >= 40 && n <= 49) || n == 59 ||
		(n >= 90 && n <= 97) || (n >= 100 && n <= 107)
}
