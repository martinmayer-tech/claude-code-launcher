package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	// spriteW is the column width of every sprite line.
	spriteW = 15
	// spriteH is the number of lines of every sprite.
	spriteH = 6
)

// padTo pads s with trailing spaces to w columns.
func padTo(s string, w int) string {
	return s + strings.Repeat(" ", max(0, w-lipgloss.Width(s)))
}

// centre pads s on both sides to w columns. The extra space goes right.
func centre(s string, w int) string {
	gap := max(0, w-lipgloss.Width(s))
	return strings.Repeat(" ", gap/2) + s + strings.Repeat(" ", gap-gap/2)
}

// orSpace returns s, or one space when s is empty.
func orSpace(s string) string {
	if s == "" {
		return " "
	}
	return s
}

// eyeRow draws two eyes in the nine columns of the face. look moves the eyes
// one column left (-1) or right (1).
func eyeRow(eye string, look int) string {
	switch look {
	case -1:
		return " " + eye + "   " + eye + "   "
	case 1:
		return "   " + eye + "   " + eye + " "
	}
	return "  " + eye + "   " + eye + "  "
}

// mochiArt describes one pose of the round, eared sprite that Mochi and the
// wave share. Every part is one column wide, except deco and mouth.
//
// The sprite has six lines: a decoration line, the ears, the top of the head,
// the eyes with a raised arm on each side, the mouth with a lowered arm on each
// side, and the base. A lifted pose drops the decoration line, moves the body up
// one line, and draws a shadow on the last line.
type mochiArt struct {
	deco       string
	earL, earR string
	eye        string
	look       int
	mouth      string
	upL, upR   string
	dnL, dnR   string
	lift       bool
}

// newMochiArt returns the resting pose, which a pose function then changes.
func newMochiArt(change func(*mochiArt)) []string {
	a := mochiArt{earL: "^", earR: "^", eye: "•", mouth: "ᴗ", dnL: "/", dnR: `\`}
	if change != nil {
		change(&a)
	}
	return a.lines()
}

func (a mochiArt) lines() []string {
	ears := "   " + orSpace(a.earL) + "       " + orSpace(a.earR) + "   "
	head := "  .---------.  "
	eyes := " " + orSpace(a.upL) + "|" + eyeRow(a.eye, a.look) + "|" + orSpace(a.upR) + " "
	mouth := " " + orSpace(a.dnL) + "|" + centre(a.mouth, 9) + "|" + orSpace(a.dnR) + " "
	base := "  `---------'  "
	if a.lift {
		return []string{ears, head, eyes, mouth, base, "    .-----.    "}
	}
	return []string{padTo(a.deco, spriteW), ears, head, eyes, mouth, base}
}

// hamuArt describes one pose of the hamster sprite. puff widens the cheeks
// from 0 to 2. deco is the line above the head, where a seed travels.
type hamuArt struct {
	deco  string
	eye   string
	mouth string
	puff  int
	arms  bool
}

func (a hamuArt) lines() []string {
	cheeks := [3]string{"    " + a.mouth + "    ", "  ( " + a.mouth + " )  ", " (  " + a.mouth + "  ) "}
	armL, armR := " ", " "
	if a.arms {
		armL, armR = "c", "ɔ"
	}
	return []string{
		padTo(a.deco, spriteW),
		"    (o)   (o)  ",
		"  .~~~~~~~~~~~.",
		" " + armL + "(" + eyeRow(a.eye, 0) + ")" + armR + " ",
		" " + " " + "(" + cheeks[a.puff] + ")" + " " + " ",
		"  `~~~~~~~~~'  ",
	}
}

// eggArt draws the egg in the middle of the sprite, moved dx columns and
// cracked to the given level from 0 to 3.
func eggArt(dx, crack int) []string {
	marks := [4]string{"   ", " v ", "/v\\", "/V\\"}
	lines := []string{
		"               ",
		"     .---.     ",
		"    /     \\    ",
		"   |  " + marks[crack] + "  |   ",
		"    \\     /    ",
		"     `---'     ",
	}
	return shiftArt(lines, dx)
}

// shiftArt moves each line dx columns to the right, or left for a negative dx.
// Every line needs at least |dx| spaces at the end it gives up.
func shiftArt(lines []string, dx int) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		switch {
		case dx > 0:
			out[i] = strings.Repeat(" ", dx) + strings.TrimSuffix(l, strings.Repeat(" ", dx))
		case dx < 0:
			out[i] = strings.TrimPrefix(l, strings.Repeat(" ", -dx)) + strings.Repeat(" ", -dx)
		default:
			out[i] = l
		}
	}
	return out
}

// chickArt draws the chick. wing is the wing glyph. A hopping chick sits one
// line higher and casts a shadow, and deco is the line above a chick on the
// ground.
func chickArt(eye, wing, deco string, hop bool) []string {
	body := []string{
		"     .---.     ",
		"    ( " + eye + "ө" + eye + " )    ",
		"  " + wing + " (     ) " + wing + "  ",
		"    `-v-v-'    ",
		centre(strings.Repeat(`/\`, 4)+"_", spriteW),
	}
	if hop {
		return append(body, "    .-----.    ")
	}
	return append([]string{padTo(deco, spriteW)}, body...)
}
