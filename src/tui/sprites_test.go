package tui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/mattn/go-runewidth"
)

// allPoses lists every pose of a character, loop and actions together.
func allPoses(c character) []pose {
	out := append([]pose{}, c.poses...)
	for _, a := range c.actions {
		out = append(out, a...)
	}
	return out
}

// artCast lists the characters that have a sprite. Neko has none.
func artCast() []character {
	var out []character
	for _, c := range cast() {
		if c.poses[0].art != nil {
			out = append(out, c)
		}
	}
	return out
}

func TestReq001EveryFaceOfACharacterHasOneWidth(t *testing.T) {
	cond := runewidth.NewCondition()
	cond.EastAsianWidth = false
	for i, c := range cast() {
		want := cond.StringWidth(c.poses[0].face)
		for j, p := range allPoses(c) {
			if got := cond.StringWidth(p.face); got != want {
				t.Errorf("character %d pose %d %q: width %d, want %d", i, j, p.face, got, want)
			}
			if got := lipgloss.Width(p.face); got != want {
				t.Errorf("character %d pose %d %q: lipgloss width %d, want %d", i, j, p.face, got, want)
			}
		}
	}
}

func TestReq001EveryCharacterHasALoopOfFourFramesOrMore(t *testing.T) {
	for name, c := range map[string]character{
		"happy": mochiHappy, "sleepy": mochiSleep, "dizzy": mochiDizzy,
		"hamu store": hamuStore, "hamu free": hamuFree,
		"piyo egg": piyoEgg, "piyo chick": piyoChick, "wave": byeWave,
	} {
		if len(c.poses) < 4 {
			t.Errorf("%s has %d poses, want 4 or more", name, len(c.poses))
		}
	}
}

func TestReq001TheFirstPoseOfEachMochiIsItsStaticFace(t *testing.T) {
	for face, c := range map[string]character{
		"(｡•ᴗ•｡)": mochiHappy, "(－ω－) z": mochiSleep, "(×﹏×) ✦ ✧": mochiDizzy, "(-_-)": mochiExited,
	} {
		if got := strings.TrimSpace(c.poses[0].face); got != face {
			t.Errorf("first face %q, want %q", got, face)
		}
	}
}

func TestReq002EveryActionOfACharacterHasOneLength(t *testing.T) {
	for _, c := range []character{mochiHappy, mochiSleep, mochiDizzy} {
		if len(c.actions) < 3 {
			t.Errorf("a character has %d idle actions, want 3 or more", len(c.actions))
		}
		for i, a := range c.actions {
			if len(a) != actionLen {
				t.Errorf("action %d has %d poses, want %d", i, len(a), actionLen)
			}
		}
	}
}

func TestReq004EverySpriteFrameHasOneShape(t *testing.T) {
	cond := runewidth.NewCondition()
	cond.EastAsianWidth = false
	if len(artCast()) < 9 {
		t.Fatalf("%d characters have a sprite, want 9 or more", len(artCast()))
	}
	for i, c := range artCast() {
		for j, p := range allPoses(c) {
			if len(p.art) != spriteH {
				t.Errorf("character %d pose %d has %d lines, want %d", i, j, len(p.art), spriteH)
			}
			for k, line := range p.art {
				if got := cond.StringWidth(line); got != spriteW {
					t.Errorf("character %d pose %d line %d %q: width %d, want %d", i, j, k, line, got, spriteW)
				}
				if got := lipgloss.Width(line); got != spriteW {
					t.Errorf("character %d pose %d line %d %q: lipgloss width %d, want %d", i, j, k, line, got, spriteW)
				}
			}
		}
	}
}

func TestReq004EachMochiStateHasItsOwnSprite(t *testing.T) {
	seen := map[string]string{}
	for name, c := range map[string]character{"happy": mochiHappy, "sleepy": mochiSleep, "dizzy": mochiDizzy, "exited": mochiExited} {
		key := strings.Join(c.poses[0].art, "\n")
		if other, ok := seen[key]; ok {
			t.Errorf("%s and %s share a first sprite", name, other)
		}
		seen[key] = name
	}
}

func TestReq004TheMovingPartsOfHappyMochiChange(t *testing.T) {
	// Rows of the sprite: 0 deco, 1 ears, 2 head, 3 eyes and raised arms, 4 mouth and arms, 5 base.
	differs := func(row int) bool {
		first := mochiHappy.poses[0].art[row]
		for _, p := range allPoses(mochiHappy) {
			if p.art[row] != first {
				return true
			}
		}
		return false
	}
	for row, part := range map[int]string{1: "ears", 3: "eyes", 4: "mouth"} {
		if !differs(row) {
			t.Errorf("happy Mochi never moves its %s", part)
		}
	}
}

func TestReq004EveryActionCharacterHasPosesForItsState(t *testing.T) {
	for name, c := range map[string]character{
		"hamu store": hamuStore, "hamu free": hamuFree, "piyo egg": piyoEgg, "piyo chick": piyoChick, "wave": byeWave,
		"falling asleep": fallAsleep, "waking": wakeUp,
	} {
		if len(c.poses) < 4 {
			t.Errorf("%s has %d poses, want 4 or more", name, len(c.poses))
		}
		if c.poses[0].art == nil {
			t.Errorf("%s has no sprite", name)
		}
	}
}
