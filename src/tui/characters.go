package tui

import (
	"encoding/binary"
	"hash/fnv"
	"strings"

	"charm.land/lipgloss/v2"
)

// pose is one frame of a character. It pairs the one-line face that a session
// row shows with the sprite that the right pane shows. Neko has no sprite.
type pose struct {
	face string
	art  []string
}

// character is one member of the cast. Every face has the width of the first
// face, and every sprite line has the width spriteW.
type character struct {
	// poses is the loop. The first pose is the static one.
	poses []pose
	// actions are the idle actions. Each one holds actionLen poses.
	actions [][]pose
	style   lipgloss.Style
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
	// actionLen is the number of poses in every idle action.
	actionLen = 6
	// waveTicks is how many animation ticks the bye wave lasts.
	waveTicks = 6
	// hatchTicks is how many animation ticks the chick stays after an update.
	hatchTicks = 6
	// burstTicks is how many animation ticks one blink-timer burst lasts. A
	// row may start one tick late.
	burstTicks = actionLen + 1
)

// newCharacter builds a character and pads every face to the widest one, loop
// and actions together.
func newCharacter(style lipgloss.Style, poses []pose, actions ...[]pose) character {
	widest := 0
	for _, p := range poses {
		widest = max(widest, lipgloss.Width(p.face))
	}
	for _, a := range actions {
		for _, p := range a {
			widest = max(widest, lipgloss.Width(p.face))
		}
	}
	pad := func(in []pose) []pose {
		out := make([]pose, len(in))
		for i, p := range in {
			p.face += strings.Repeat(" ", widest-lipgloss.Width(p.face))
			p.art = plainArt(p.art)
			out[i] = p
		}
		return out
	}
	c := character{poses: pad(poses), style: style}
	for _, a := range actions {
		c.actions = append(c.actions, pad(a))
	}
	return c
}

// artGlyphs maps the kaomoji glyphs of a face to ASCII for the sprites, because
// the font of the freeze images draws those glyphs as boxes.
var artGlyphs = strings.NewReplacer("ᴗ", "u", "ω", "w", "●", "O", "◕", "o", "˘", "-", "✦", "*", "✧", "+", "♪", "~", "ө", "o")

// plainArt returns the sprite lines with ASCII glyphs.
func plainArt(lines []string) []string {
	if lines == nil {
		return nil
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = artGlyphs.Replace(l)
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

// seedOf hashes a session name to a stable number.
func seedOf(name string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	return h.Sum32()
}

// mix combines a seed and a counter into a stable pseudo-random number.
func mix(seed uint32, n int) uint32 {
	var b [8]byte
	binary.LittleEndian.PutUint32(b[:4], seed)
	binary.LittleEndian.PutUint32(b[4:], uint32(n))
	h := fnv.New32a()
	_, _ = h.Write(b[:])
	return h.Sum32()
}

// at returns the pose of a looping character at animation tick t. The seed
// moves the row's start in the loop. After each pass of the loop, an idle
// action plays that the seed and the pass number pick.
func (c character) at(t int, seed uint32) pose {
	loop := len(c.poses)
	t += int(seed % uint32(loop))
	if len(c.actions) == 0 {
		return c.poses[t%loop]
	}
	cycle := loop + actionLen
	pass, p := t/cycle, t%cycle
	if p < loop {
		return c.poses[p]
	}
	return c.actions[mix(seed, pass)%uint32(len(c.actions))][p-loop]
}

// burstAt returns the pose of a resting character during a burst. The burst is
// elapsed ticks old and the blink timer has fired beat times. The seed picks the
// idle action and delays the row's start by none or one tick.
func (c character) burstAt(elapsed int, seed uint32, beat int) pose {
	i := elapsed - int(seed&1)
	if i < 0 || i >= actionLen || len(c.actions) == 0 {
		return c.poses[0]
	}
	return c.actions[mix(seed, beat)%uint32(len(c.actions))][i]
}

// frame returns the face at step n. The step wraps around the loop.
func (c character) frame(n int) string {
	return c.poses[n%len(c.poses)].face
}

// render draws the face at step n in the character's colour.
func (c character) render(n int) string {
	return c.style.Render(c.frame(n))
}

func mo(change func(*mochiArt)) []string { return newMochiArt(change) }

// Mochi, happy. The loop shows the resting face and its small moves. The idle
// actions play on a blink-timer burst.
var mochiHappy = newCharacter(pink,
	[]pose{
		{"(｡•ᴗ•｡)", mo(nil)},
		{"(｡-ᴗ-｡)", mo(func(a *mochiArt) { a.eye = "-" })},
		{"(｡•ᴗ•｡) ", mo(func(a *mochiArt) { a.look = -1 })},
		{" (｡•ᴗ•｡)", mo(func(a *mochiArt) { a.look = 1 })},
		{"(｡•ᴗ•｡)", mo(func(a *mochiArt) { a.earL, a.earR = "~", "^" })},
		{"(｡•ᴗ•｡)", mo(func(a *mochiArt) { a.mouth = "w" })},
	},
	happyBlink(), happyBounce(), happyGlance(), happyYawn(), happyStretch(),
)

func happyOpen() pose  { return pose{"(｡•ᴗ•｡)", mo(nil)} }
func happyShut() pose  { return pose{"(｡-ᴗ-｡)", mo(func(a *mochiArt) { a.eye = "-" })} }
func happyLeft() pose  { return pose{"(｡•ᴗ•｡) ", mo(func(a *mochiArt) { a.look = -1 })} }
func happyRight() pose { return pose{" (｡•ᴗ•｡)", mo(func(a *mochiArt) { a.look = 1 })} }

// happyBlink blinks twice.
func happyBlink() []pose {
	return []pose{happyOpen(), happyShut(), happyOpen(), happyOpen(), happyShut(), happyOpen()}
}

// happyBounce hops twice with the arms up.
func happyBounce() []pose {
	up := pose{`\(｡•ᴗ•｡)/`, mo(func(a *mochiArt) {
		a.lift, a.upL, a.upR, a.dnL, a.dnR, a.deco = true, `\`, "/", " ", " ", ""
		a.mouth = "O"
	})}
	return []pose{happyOpen(), up, happyOpen(), up, happyOpen(), happyOpen()}
}

// happyGlance looks left, then right.
func happyGlance() []pose {
	return []pose{happyLeft(), happyLeft(), happyRight(), happyRight(), happyOpen(), happyOpen()}
}

// happyYawn opens the mouth wide and squeezes the eyes shut.
func happyYawn() []pose {
	yawn := func(mouth, face string) pose {
		return pose{face, mo(func(a *mochiArt) { a.eye, a.mouth, a.deco = "-", mouth, "" })}
	}
	return []pose{happyOpen(), yawn("o", "(｡-o-｡)"), yawn("O", "(｡-O-｡)"), yawn("O", "(｡-O-｡)"), yawn("o", "(｡-o-｡)"), happyOpen()}
}

// happyStretch raises both arms, then lowers them.
func happyStretch() []pose {
	reach := func(face string, ears string) pose {
		return pose{face, mo(func(a *mochiArt) {
			a.eye, a.upL, a.upR, a.dnL, a.dnR = "-", `\`, "/", " ", " "
			a.earL, a.earR = ears, ears
		})}
	}
	return []pose{happyOpen(), reach(`\(｡-ᴗ-｡)/`, "^"), reach(`\(｡-ᴗ-｡)/`, "v"), reach(`\(｡-ᴗ-｡)/`, "v"), reach(`\(｡-ᴗ-｡)/`, "^"), happyOpen()}
}

func sleepArt(deco, mouth, ear string) []string {
	return mo(func(a *mochiArt) {
		a.deco, a.eye, a.mouth, a.earL, a.earR = padTo("          "+deco, spriteW), "-", mouth, ear, ear
	})
}

// Mochi, sleepy. The Zs grow and shrink while Mochi breathes.
var mochiSleep = newCharacter(lilac,
	[]pose{
		{"(－ω－) z", sleepArt("z", "ω", "v")},
		{"(－ω－) zZ", sleepArt("zZ", "ω", "v")},
		{"(－ω－) zZz", sleepArt("zZz", "ω", "v")},
		{"(－ω－) zZz", sleepArt("zZz", "ω", "~")},
		{"(－ω－) zZ", sleepArt("zZ", "o", "v")},
		{"(－ω－) z", sleepArt("z", "o", "v")},
	},
	[]pose{
		{"(－ω－) z", sleepArt("z", "ω", "v")},
		{"(－o－) zZ", sleepArt("zZ", "o", "v")},
		{"(－O－) zZz", sleepArt("zZz", "O", "v")},
		{"(－o－) zZ", sleepArt("zZ", "o", "v")},
		{"(－ω－) z", sleepArt("z", "ω", "v")},
		{"(－ω－) z", sleepArt("z", "ω", "v")},
	},
	[]pose{
		{"(－ω－) ♪", sleepArt("♪", "ω", "v")},
		{"(－ᴗ－) ♪", sleepArt("♪", "ᴗ", "v")},
		{"(－ᴗ－) ♪♪", sleepArt("♪♪", "ᴗ", "^")},
		{"(－ᴗ－) ♪", sleepArt("♪", "ᴗ", "^")},
		{"(－ω－) ♪", sleepArt("♪", "ω", "v")},
		{"(－ω－) z", sleepArt("z", "ω", "v")},
	},
	[]pose{
		{"(－ω－) z", sleepArt("z", "ω", "v")},
		{"(－ω－) z", sleepArt("z", "ω", "~")},
		{"(－ω－) z", sleepArt("z", "ω", "v")},
		{"(－ω－) z", sleepArt("z", "ω", "~")},
		{"(－ω－) zZ", sleepArt("zZ", "ω", "v")},
		{"(－ω－) z", sleepArt("z", "ω", "v")},
	},
)

func dizzyArt(deco, eye string, up bool) []string {
	return mo(func(a *mochiArt) {
		a.deco, a.eye, a.mouth = padTo(deco, spriteW), eye, "~"
		a.earL, a.earR = "*", "*"
		if up {
			a.upL, a.upR, a.dnL, a.dnR = `\`, "/", " ", " "
		}
	})
}

// Mochi, dizzy. The sparks twinkle and the eyes spin.
var mochiDizzy = newCharacter(peach,
	[]pose{
		{"(×﹏×) ✦ ✧", dizzyArt("   ✦       ✧   ", "×", false)},
		{"(×﹏×) ✧ ✦", dizzyArt("   ✧       ✦   ", "×", true)},
		{"(@﹏@) ✦ ✧", dizzyArt("   ✦       ✧   ", "@", false)},
		{"(@﹏@) ✧ ✦", dizzyArt("   ✧       ✦   ", "@", true)},
	},
	[]pose{
		{"(×﹏×) ✦ ✧", dizzyArt("   ✦       ✧   ", "×", false)},
		{"(×﹏×)ﾉ ✦", dizzyArt("  ✦    ✧    ✦  ", "×", true)},
		{"(×﹏×) ✧ ✦", dizzyArt("   ✧       ✦   ", "×", false)},
		{" (×﹏×) ✧", dizzyArt("  ✧    ✦    ✧  ", "×", true)},
		{"(×﹏×) ✦ ✧", dizzyArt("   ✦       ✧   ", "×", false)},
		{"(×﹏×) ✦ ✧", dizzyArt("   ✦       ✧   ", "×", false)},
	},
	[]pose{
		{"(@﹏@) ✦ ✧", dizzyArt("   ✦       ✧   ", "@", false)},
		{"(@﹏@) ✧ ✦", dizzyArt("   ✧       ✦   ", "@", true)},
		{"(＠﹏＠) ✦", dizzyArt("  ✦   ✧   ✦   ", "@", false)},
		{"(@﹏@) ✧ ✦", dizzyArt("   ✧       ✦   ", "@", true)},
		{"(@﹏@) ✦ ✧", dizzyArt("   ✦       ✧   ", "@", false)},
		{"(×﹏×) ✦ ✧", dizzyArt("   ✦       ✧   ", "×", false)},
	},
	[]pose{
		{"(×﹏×) ✦ ✧", dizzyArt("   ✦       ✧   ", "×", false)},
		{"(×﹏×) ✧ ✧", dizzyArt("   ✧       ✧   ", "×", true)},
		{"(×﹏×) ✦ ✦", dizzyArt("   ✦       ✦   ", "×", false)},
		{"(×﹏×) ✧ ✧", dizzyArt("   ✧       ✧   ", "×", true)},
		{"(×﹏×) ✦ ✧", dizzyArt("   ✦       ✧   ", "×", false)},
		{"(×﹏×) ✦ ✧", dizzyArt("   ✦       ✧   ", "×", false)},
	},
)

// mochiExited is a still face, so an exited row starts no timer.
var mochiExited = newCharacter(faded, []pose{{"(-_-)", mo(func(a *mochiArt) {
	a.eye, a.mouth, a.earL, a.earR, a.dnL, a.dnR = "-", "_", "-", "-", "|", "|"
})}})

func hamu(face string, a hamuArt) pose { return pose{face, a.lines()} }

// hamuStore stuffs a seed into the cheeks. The cheeks grow while Hamu works.
var hamuStore = newCharacter(peach, []pose{
	hamu("(っ˘ω˘ς )", hamuArt{deco: "        .      ", eye: "˘", mouth: "ω"}),
	hamu("(っ◕ω◕ς )", hamuArt{deco: "      .        ", eye: "◕", mouth: "ω"}),
	hamu("(っ●ω●ς )", hamuArt{deco: "     .         ", eye: "●", mouth: "ω", puff: 1, arms: true}),
	hamu("(っ●o●ς )", hamuArt{eye: "●", mouth: "o", puff: 1, arms: true}),
	hamu("(っ●O●ς )", hamuArt{eye: "●", mouth: "O", puff: 2, arms: true}),
	hamu("(っ●ω●ς )", hamuArt{eye: "●", mouth: "ω", puff: 2}),
})

// hamuFree empties the cheeks, the other way round.
var hamuFree = newCharacter(peach, []pose{
	hamu("(っ●ω●ς )", hamuArt{eye: "●", mouth: "ω", puff: 2}),
	hamu("(っ●O●ς )", hamuArt{eye: "●", mouth: "O", puff: 2, arms: true}),
	hamu("(っ●o●ς )", hamuArt{deco: "        .      ", eye: "●", mouth: "o", puff: 1, arms: true}),
	hamu("(っ◕ω◕ς )", hamuArt{deco: "      .        ", eye: "◕", mouth: "ω", puff: 1}),
	hamu("(っ◕ω◕ς )", hamuArt{deco: "    .          ", eye: "◕", mouth: "ω"}),
	hamu("(っ˘ω˘ς )", hamuArt{eye: "˘", mouth: "ω"}),
})

// piyoEgg rocks while the update job runs, and its cracks grow.
var piyoEgg = newCharacter(peach, []pose{
	{"( ◯ )", eggArt(0, 0)},
	{"(◯  )", eggArt(-2, 0)},
	{"( ◯ )", eggArt(0, 1)},
	{"(  ◯)", eggArt(2, 1)},
	{"( ◯ )", eggArt(0, 2)},
	{"(◯  )", eggArt(-1, 2)},
})

// piyoChick hatches when the job ends.
var piyoChick = newCharacter(peach, []pose{
	{"( •ө• )", chickArt("•", "~", "", false)},
	{"( •ө• )♪", chickArt("•", "/", "      ♪        ", false)},
	{"( ^ө^ )", chickArt("^", "~", "", true)},
	{"( •ө• )", chickArt("•", "/", "", false)},
	{"( •ө• )♪", chickArt("•", "~", "         ♪     ", false)},
	{"( -ө- )", chickArt("-", "/", "", false)},
})

func wavePose(face string, change func(*mochiArt)) pose { return pose{face, mo(change)} }

// byeWave waves for a session that a close or an exit ended, then fades.
var byeWave = newCharacter(pink, []pose{
	wavePose("(｡•ᴗ•｡)ﾉ ", func(a *mochiArt) { a.upR, a.dnR = "/", " " }),
	wavePose("(｡•ᴗ•｡)ﾉ゛", func(a *mochiArt) { a.upR, a.dnR, a.deco = "/", " ", "            ~  " }),
	wavePose("(｡•ᴗ•｡)ﾉ ", func(a *mochiArt) { a.upR, a.dnR = "|", " " }),
	wavePose("(｡•ᴗ•｡)ﾉ゛", func(a *mochiArt) { a.upR, a.dnR, a.deco = "/", " ", "            ~~ " }),
	wavePose("(｡•ᴗ•｡)ﾉ ", func(a *mochiArt) { a.upR, a.dnR, a.mouth = "|", " ", "o" }),
	wavePose("(｡˘ᴗ˘｡)  ", func(a *mochiArt) { a.eye = "˘" }),
})

// fallAsleep plays when a running session starts to wait.
var fallAsleep = newCharacter(lilac, []pose{
	{"(｡•ᴗ•｡)", mo(nil)},
	{"(｡-ᴗ-｡)", mo(func(a *mochiArt) { a.eye = "-" })},
	{"(｡-ω-｡)", mo(func(a *mochiArt) { a.eye, a.mouth = "-", "ω" })},
	{"(－ω－)", sleepArt("", "ω", "v")},
	{"(－ω－) z", sleepArt("z", "ω", "v")},
})

// wakeUp plays when a waiting session starts to run.
var wakeUp = newCharacter(pink, []pose{
	{"(－ω－) zZz", sleepArt("zZz", "ω", "v")},
	{"(－ω－) z", sleepArt("z", "ω", "~")},
	{"(｡-ω-｡)", mo(func(a *mochiArt) { a.eye, a.mouth = "-", "ω" })},
	{"(｡•ᴗ•｡)!", mo(func(a *mochiArt) { a.deco = "          !    " })},
	{"(｡•ᴗ•｡)", mo(nil)},
})

// neko trots across a lane while a project opens. It has no sprite.
var neko = newCharacter(mint, nekoPoses())

func nekoPoses() []pose {
	frames := trotFrames()
	out := make([]pose, len(frames))
	for i, f := range frames {
		out[i] = pose{face: f}
	}
	return out
}

// cast lists every character, for tests and for the width column.
func cast() []character {
	return []character{
		mochiHappy, mochiSleep, mochiDizzy, mochiExited, neko, hamuStore, hamuFree,
		piyoEgg, piyoChick, byeWave, fallAsleep, wakeUp,
	}
}

// faceCharacters are the characters that share the face column of a session row.
func faceCharacters() []character {
	return []character{mochiHappy, mochiSleep, mochiDizzy, mochiExited, byeWave, fallAsleep, wakeUp}
}

// columnWidth is the width of the character column before a session name.
func columnWidth() int {
	w := 0
	for _, c := range faceCharacters() {
		w = max(w, lipgloss.Width(c.poses[0].face))
	}
	return w
}

// sessionCharacter picks the character for a session status.
func sessionCharacter(status string) character {
	switch status {
	case "running":
		return mochiHappy
	case "waiting":
		return mochiSleep
	case "exited":
		return mochiExited
	default:
		return mochiDizzy
	}
}

// transition is the short pose list that a session row plays after its status
// changed.
type transition struct {
	char character
	left int
	// fades is true for the wave, which draws its last tick in a faded colour.
	fades bool
}

// newTransition picks the transition for a status change.
func newTransition(from, to string) (transition, bool) {
	switch {
	case to == "exited":
		return transition{char: byeWave, left: len(byeWave.poses), fades: true}, true
	case from == "running" && to == "waiting":
		return transition{char: fallAsleep, left: len(fallAsleep.poses)}, true
	case from == "waiting" && to == "running":
		return transition{char: wakeUp, left: len(wakeUp.poses)}, true
	}
	return transition{}, false
}

// pose is the pose to show now.
func (t transition) pose() pose { return t.char.poses[len(t.char.poses)-t.left] }

// style is the colour to show now.
func (t transition) style() lipgloss.Style {
	if t.fades && t.left == 1 {
		return faded
	}
	return t.char.style
}
