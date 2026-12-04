package book

import (
	"reflect"
	"testing"
)

// Regression for #205: *** / ___ and CommonMark spaced thematic breaks must
// stay on their own line instead of joining the neighbouring paragraph or
// being parsed as list items. Setext underlines and --- rules stay as they are.
func TestIssue205_ThematicBreakNotMergedIntoProse(t *testing.T) {
	cases := []struct {
		name string
		raw  []string
		want []string
	}{
		{"more-star", []string{"more", "***"}, []string{"more", "", "***"}},
		{"star-more", []string{"***", "more text here"}, []string{"***", "", "  more text here"}},
		{"more-under", []string{"more", "___"}, []string{"more", "", "___"}},
		{"under-more", []string{"___", "more text here"}, []string{"___", "", "  more text here"}},
		{"issue-fixture", []string{"# T", "", "more", "***"}, []string{"# T", "", "  more", "", "***"}},
		{"spaced-star-not-list", []string{"more", "* * *", "* next"}, []string{"more", "", "* * *", "", "* next"}},
		{"spaced-under", []string{"more", "_ _ _", "text"}, []string{"more", "", "_ _ _", "", "  text"}},
		{"spaced-dash-not-list", []string{"- item", "- - -", "- next"}, []string{"- item", "", "- - -", "", "- next"}},
		{"setext-preserved", []string{"Title", "---"}, []string{"## Title"}},
		{"dash-rule-preserved", []string{"---", "more"}, []string{"---", "", "  more"}},
		{"two-markers-stay-prose", []string{"more", "**"}, []string{"more **"}},
		{"trailing-text-stays-prose", []string{"more", "*** text"}, []string{"more *** text"}},
		{"plus-stays-list", []string{"+ + +", "+ next"}, []string{"+ + +", "+ next"}},
		{"indented-code-stays-code", []string{"    ***"}, []string{"    ***"}},
		{"three-space-indent", []string{"more", "   ***"}, []string{"more", "", "***"}},
		{"tab-separated-markers", []string{"more", "*\t*\t*"}, []string{"more", "", "* * *"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := readDisplayLines(t, tc.raw, 60)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("display lines = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestIssue205_IndentedCodeIsNotThematicBreak(t *testing.T) {
	if isThematicBreak("    ***") || !isThematicBreak("   ***") || isThematicBreak(" ") || isThematicBreak("   ") {
		t.Fatalf("indent cap: four=%v three=%v space=%v blank=%v", isThematicBreak("    ***"), isThematicBreak("   ***"), isThematicBreak(" "), isThematicBreak("   "))
	}
	if isListItem("    * item") {
		t.Fatal("indented code must not be a list item")
	}
}

func TestIssue205_ThematicBreakProvenance(t *testing.T) {
	lines := formatParagraphsWithProvenance([]string{"more", "***"}, 60)
	if got, want := formattedRawLines(lines), []int{0, -1, 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("raw provenance = %v, want %v", got, want)
	}
}
