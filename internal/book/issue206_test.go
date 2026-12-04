package book

import (
	"strings"
	"testing"
)

// TestIssue206_ReadStripsTerminalControls is the minimised #206 repro:
// file content must not keep C0 controls other than tab, nor DEL or C1.
// Printable bytes inside an OSC/CSI sequence stay; they are not controls.
// The replay therefore keeps "]0;" and "[2J" and becomes "Hello ]0;PWNED[2Jworld".
func TestIssue206_ReadStripsTerminalControls(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{name: "esc", in: "A\x1bB", want: []string{"AB"}},
		{name: "osc", in: "Hello \x1b]0;PWNED\x07world", want: []string{"Hello ]0;PWNEDworld"}},
		{name: "csi", in: "Hello \x1b[2Jworld", want: []string{"Hello [2Jworld"}},
		{name: "nul", in: "A\x00B", want: []string{"AB"}},
		{name: "bel", in: "A\x07B", want: []string{"AB"}},
		{name: "del", in: "A\x7fB", want: []string{"AB"}},
		{name: "c1-start", in: "A\u0080B", want: []string{"AB"}},
		{name: "c1-end", in: "A\u009fB", want: []string{"AB"}},
		{name: "c0-us", in: "A\x1fB", want: []string{"AB"}},
		{name: "tab", in: "A\tB", want: []string{"A\tB"}},
		{name: "space", in: "A B", want: []string{"A B"}},
		{name: "tilde", in: "A~B", want: []string{"A~B"}},
		{name: "nbsp", in: "A\u00a0B", want: []string{"A\u00a0B"}},
		{name: "emoji", in: "Hi 😀", want: []string{"Hi 😀"}},
		{name: "lines", in: "A\x1b\nB\x00", want: []string{"A", "B"}},
		{name: "cr", in: "A\rB\x1b", want: []string{"A", "B"}},
		{name: "replay", in: "Hello \x1b]0;PWNED\x07\x1b[2Jworld", want: []string{"Hello ]0;PWNED[2Jworld"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := readPlainLines(t, tc.in)
			if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
				t.Fatalf("lines = %#v, want %#v", got, tc.want)
			}
			assertNoTerminalControls(t, got)
		})
	}
}

func TestIssue206_MarkdownAndPlainTextBothStrip(t *testing.T) {
	const input = "# T\n\nHello \x1b]0;PWNED\x07\x1b[2Jworld\n"
	for _, plain := range []bool{false, true} {
		b, err := Read(strings.NewReader(input), "t", 80, 24, plain)
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for i := 0; i < b.PageCount(); i++ {
			lines = append(lines, b.Page(i).Lines...)
		}
		assertNoTerminalControls(t, lines)
		joined := strings.Join(lines, "\n")
		if !strings.Contains(joined, "Hello ]0;PWNED[2Jworld") {
			t.Fatalf("plain=%v lines = %q, want printable replay text", plain, joined)
		}
	}
}

func readPlainLines(t *testing.T, input string) []string {
	t.Helper()
	b, err := Read(strings.NewReader(input), "t", 80, 24, true)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for i := 0; i < b.PageCount(); i++ {
		lines = append(lines, b.Page(i).Lines...)
	}
	return lines
}

func assertNoTerminalControls(t *testing.T, lines []string) {
	t.Helper()
	for _, line := range lines {
		for _, r := range line {
			if r == '\t' || r == '\n' || r == '\r' {
				continue
			}
			if r <= 0x1F || (r >= 0x7F && r <= 0x9F) {
				t.Fatalf("line %q contains control %#U", line, r)
			}
		}
	}
}
