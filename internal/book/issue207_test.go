package book

import (
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"
)

// Regression for #207: multi-rune emoji (ZWJ sequences, skin-tone modifiers,
// flag pairs, keycaps) are single grapheme clusters and must stay whole on
// one display line. Per-rune wrapping tore them across lines, e.g. the
// width-60 replay split 👨‍👩‍👧‍👦 as "…👨‍" / "👩‍👧‍👦…".
func TestIssue207_ZWJFamilyStaysWholeAtWidth60(t *testing.T) {
	line := "word word word word word word word word word word word 👨‍👩‍👧‍👦 word word word word word word"
	wrapped := WrapLines([]string{line}, 60)
	assertEmojiWhole(t, wrapped, "👨‍👩‍👧‍👦", 60)

	lines := readDisplayLines(t, []string{"# T", "", line}, 60)
	assertEmojiWhole(t, lines, "👨‍👩‍👧‍👦", 60)
}

func TestIssue207_EmojiClustersStayWhole(t *testing.T) {
	emojis := []struct {
		name  string
		emoji string
	}{
		{"zwj-family", "👨‍👩‍👧‍👦"},
		{"skin-tone", "👍🏽"},
		{"flag", "🇺🇸"},
		{"keycap", "1️⃣"},
	}
	for _, e := range emojis {
		for _, width := range []int{10, 15, 30} {
			// Sweep every filler alignment: at some alignment the wrap
			// boundary falls inside the cluster. All must keep it whole.
			for filler := 0; filler < width; filler++ {
				text := strings.TrimSpace(strings.Repeat("a", filler) + " " + e.emoji + " " + strings.Repeat("b", 20))
				wrapped := WrapLines([]string{text}, width)
				assertEmojiWhole(t, wrapped, e.emoji, width)
			}
		}
	}
}

func TestIssue207_SingleClusterWiderThanPageStaysWhole(t *testing.T) {
	for _, emoji := range []string{"👨‍👩‍👧‍👦", "👍🏽"} {
		wrapped := WrapLines([]string{emoji}, 1)
		if len(wrapped) != 1 || wrapped[0] != emoji {
			t.Fatalf("WrapLines(%q, 1) = %q, want [%q]", emoji, wrapped, emoji)
		}
	}
}

func assertEmojiWhole(t *testing.T, lines []string, emoji string, width int) {
	t.Helper()
	count := 0
	for _, line := range lines {
		if strings.Contains(line, emoji) {
			count++
		}
		if strings.HasSuffix(line, "\u200d") {
			t.Fatalf("line ends with ZWJ: %q (all lines %q)", line, lines)
		}
		if got := runewidth.StringWidth(line); got > width {
			t.Fatalf("line %q has display width %d > %d (all lines %q)", line, got, width, lines)
		}
	}
	if count != 1 {
		t.Fatalf("emoji %q appears in %d lines, want exactly 1 (lines %q)", emoji, count, lines)
	}
}
