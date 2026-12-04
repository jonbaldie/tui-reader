package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jonbaldie/tui-reader/internal/book"
)

func writeTempFile(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	return path
}

// ==================== parseArgs ====================

func TestParseArgs_PlainPath(t *testing.T) {
	parsed, err := parseArgs([]string{"book.md"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if parsed.path != "book.md" {
		t.Errorf("path = %q, want %q", parsed.path, "book.md")
	}
	if parsed.dumpMode {
		t.Error("dumpMode = true, want false")
	}
	if parsed.dumpPages != 0 {
		t.Errorf("dumpPages = %d, want 0", parsed.dumpPages)
	}
}

func TestParseArgs_DumpFlag(t *testing.T) {
	parsed, err := parseArgs([]string{"--dump", "book.md"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if parsed.path != "book.md" {
		t.Errorf("path = %q, want %q", parsed.path, "book.md")
	}
	if !parsed.dumpMode {
		t.Error("dumpMode = false, want true")
	}
	if parsed.dumpPages != 0 {
		t.Errorf("dumpPages = %d, want 0", parsed.dumpPages)
	}
}

func TestParseArgs_DumpWithCount(t *testing.T) {
	parsed, err := parseArgs([]string{"--dump=3", "book.md"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if parsed.path != "book.md" {
		t.Errorf("path = %q, want %q", parsed.path, "book.md")
	}
	if !parsed.dumpMode {
		t.Error("dumpMode = false, want true")
	}
	if parsed.dumpPages != 3 {
		t.Errorf("dumpPages = %d, want 3", parsed.dumpPages)
	}
}

func TestParseArgs_OnlyFlagNoPath(t *testing.T) {
	parsed, err := parseArgs([]string{"--dump"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if parsed.path != "" {
		t.Errorf("path = %q, want empty", parsed.path)
	}
	if !parsed.dumpMode {
		t.Error("dumpMode = false, want true")
	}
}

func TestParseArgs_OrderIndependent(t *testing.T) {
	parsed, err := parseArgs([]string{"book.md", "--dump=5"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if parsed.path != "book.md" {
		t.Errorf("path = %q, want %q", parsed.path, "book.md")
	}
	if !parsed.dumpMode || parsed.dumpPages != 5 {
		t.Errorf("dumpMode=%v dumpPages=%d, want true 5", parsed.dumpMode, parsed.dumpPages)
	}
}

func TestParseArgs_NoDumpKeepsPagesZero(t *testing.T) {
	// Guards against dumpPages being parsed from a plain path.
	parsed, err := parseArgs([]string{"chapter5.md"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if parsed.dumpPages != 0 {
		t.Errorf("dumpPages = %d, want 0", parsed.dumpPages)
	}
}

// ==================== renderDump ====================

// dumpBook builds a small multi-page book for dump tests.
func dumpBook(t *testing.T) *book.Book {
	t.Helper()
	var sb strings.Builder
	// 200 distinct non-blank lines -> many pages at height 20.
	for i := 0; i < 200; i++ {
		sb.WriteString("Line number ")
		sb.WriteByte(byte('A' + i%26))
		sb.WriteString("\n")
	}
	path := writeTempFile(t, "my-book.md", sb.String())
	b, err := book.NewBook(path, 62, 20)
	if err != nil {
		t.Fatalf("NewBook: %v", err)
	}
	return b
}

func countPageBlocks(out string) int {
	return strings.Count(out, "── Page ")
}

func TestRenderDump_AllPages(t *testing.T) {
	b := dumpBook(t)
	out := renderDump(b, 0)
	if got := countPageBlocks(out); got != b.PageCount() {
		t.Errorf("rendered %d page blocks, want %d", got, b.PageCount())
	}
}

func TestRenderDump_MaxPagesTruncates(t *testing.T) {
	b := dumpBook(t)
	if b.PageCount() < 3 {
		t.Fatalf("need >=3 pages, got %d", b.PageCount())
	}
	out := renderDump(b, 2)
	if got := countPageBlocks(out); got != 2 {
		t.Errorf("rendered %d page blocks, want 2", got)
	}
}

func TestRenderDump_MaxPagesZeroMeansAll(t *testing.T) {
	b := dumpBook(t)
	out := renderDump(b, 0)
	if got := countPageBlocks(out); got != b.PageCount() {
		t.Errorf("with 0 rendered %d blocks, want all %d", got, b.PageCount())
	}
}

func TestRenderDump_MaxPagesLargerThanTotal(t *testing.T) {
	b := dumpBook(t)
	out := renderDump(b, b.PageCount()+100)
	if got := countPageBlocks(out); got != b.PageCount() {
		t.Errorf("rendered %d blocks, want %d", got, b.PageCount())
	}
}

func TestRenderDump_PageNumbersAreOneBased(t *testing.T) {
	b := dumpBook(t)
	out := renderDump(b, 2)
	if !strings.Contains(out, "Page 1 of") {
		t.Error("expected 'Page 1 of' in output (1-based numbering)")
	}
	if !strings.Contains(out, "Page 2 of") {
		t.Error("expected 'Page 2 of' in output")
	}
	if strings.Contains(out, "Page 0 of") {
		t.Error("page numbering must not be 0-based")
	}
	if strings.Contains(out, "Page 3 of") {
		t.Error("must not render a third page when maxPages=2")
	}
}

func TestRenderDump_TotalShowsFullCount(t *testing.T) {
	b := dumpBook(t)
	out := renderDump(b, 1)
	// Even when truncated, "of N" must reflect the real total page count.
	want := "of " + itoa(b.PageCount())
	if !strings.Contains(out, want) {
		t.Errorf("expected %q in header, got:\n%s", want, firstLine(out))
	}
}

func TestRenderDump_TitleInHeader(t *testing.T) {
	b := dumpBook(t)
	out := renderDump(b, 1)
	if !strings.Contains(out, b.Title) {
		t.Errorf("header missing title %q", b.Title)
	}
	if b.Title != "My Book" {
		t.Errorf("title = %q, want %q", b.Title, "My Book")
	}
}

func TestRenderDump_ContainsPageContent(t *testing.T) {
	b := dumpBook(t)
	out := renderDump(b, 1)
	// First content line of page 0 should appear, prefixed by the gutter.
	first := b.Page(0).Lines[0]
	if !strings.Contains(out, "│  "+first) {
		t.Errorf("expected gutter-prefixed content line %q in output", first)
	}
}

func TestRenderDump_PadsToTwentyLines(t *testing.T) {
	// A book whose last page has fewer than 20 lines must be padded so each
	// page block spans a fixed height.
	path := writeTempFile(t, "short.md", "only one line\n")
	b, err := book.NewBook(path, 62, 20)
	if err != nil {
		t.Fatalf("NewBook: %v", err)
	}
	out := renderDump(b, 0)
	// Count bare gutter lines "│" (no following content).
	bareGutters := 0
	for _, ln := range strings.Split(out, "\n") {
		if ln == "│" {
			bareGutters++
		}
	}
	// 1 leading "│" + (20 - contentLines) padding + 1 trailing "│".
	contentLines := len(b.Page(0).Lines)
	want := 1 + (20 - contentLines) + 1
	if bareGutters != want {
		t.Errorf("bare gutter lines = %d, want %d (pad to 20, content=%d)", bareGutters, want, contentLines)
	}
}

func TestRenderDump_PadsToBookPageHeight(t *testing.T) {
	path := writeTempFile(t, "short.md", "only one line\n")
	b, err := book.NewBook(path, 62, 20)
	if err != nil {
		t.Fatalf("NewBook: %v", err)
	}
	b.Reflow(62, 3)

	out := renderDump(b, 0)
	bareGutters := 0
	for _, ln := range strings.Split(out, "\n") {
		if ln == "│" {
			bareGutters++
		}
	}

	contentLines := len(b.Page(0).Lines)
	want := 1 + (b.PageHeight() - contentLines) + 1
	if bareGutters != want {
		t.Errorf("bare gutter lines = %d, want %d (pad to book height %d, content=%d)", bareGutters, want, b.PageHeight(), contentLines)
	}
}

func TestRenderDump_BlankLineBetweenPagesOnly(t *testing.T) {
	b := dumpBook(t)
	out := renderDump(b, 3)
	// There must be exactly (pages-1) inter-page blank separators: a blank
	// line immediately following a page's closing border.
	border := "└────────────────────────────────┘"
	segments := strings.Split(out, border)
	// segments: [before p1][between p1,p2][between p2,p3][after p3]
	// The first three borders each terminate a page; a separator blank line
	// follows all but the last.
	separators := 0
	for i := 1; i < len(segments)-1; i++ {
		if strings.HasPrefix(segments[i], "\n\n") {
			separators++
		}
	}
	if separators != 2 {
		t.Errorf("inter-page separators = %d, want 2", separators)
	}
	// The final page must not be followed by a trailing separator blank line.
	last := segments[len(segments)-1]
	if last == "\n\n" {
		t.Error("unexpected trailing blank line after final page")
	}
}

func TestRenderDump_EmptyWhenMaxPagesNegativelyUnreachable(t *testing.T) {
	// maxPages must only shrink total, never grow it; with maxPages <= 0 we
	// render all pages (covered above) — here confirm a single-page render.
	path := writeTempFile(t, "one.md", "hello\n")
	b, err := book.NewBook(path, 62, 20)
	if err != nil {
		t.Fatalf("NewBook: %v", err)
	}
	out := renderDump(b, 0)
	if got := countPageBlocks(out); got != 1 {
		t.Errorf("page blocks = %d, want 1", got)
	}
}

// ==================== run ====================

func TestRun_NoArgs(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run(nil, &out, &errBuf)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "Usage:") {
		t.Errorf("expected usage on stderr, got %q", errBuf.String())
	}
	if out.Len() != 0 {
		t.Errorf("expected no stdout, got %q", out.String())
	}
}

func TestRun_OnlyFlagNoPath(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"--dump"}, &out, &errBuf)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "Usage:") {
		t.Errorf("expected usage on stderr, got %q", errBuf.String())
	}
}

func TestRun_DumpStripsFileTerminalControls(t *testing.T) {
	path := writeTempFile(t, "ansi.md", "# T\n\nHello \x1b]0;PWNED\x07\x1b[2Jworld\n")
	var out, errBuf bytes.Buffer
	code := run([]string{"--dump", path}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q", code, errBuf.String())
	}
	dumped := out.String()
	if strings.ContainsRune(dumped, '\x1b') || strings.ContainsRune(dumped, '\x07') || strings.ContainsRune(dumped, 0) {
		t.Fatalf("dump still contains a file-content control:\n%s", dumped)
	}
	if !strings.Contains(dumped, "Hello ]0;PWNED[2Jworld") {
		t.Fatalf("dump = %q, want printable replay text without OSC/CSI controls", dumped)
	}
}

func TestRun_DumpValidFile(t *testing.T) {
	path := writeTempFile(t, "doc.md", "# Title\n\nSome content here.\n")
	var out, errBuf bytes.Buffer
	code := run([]string{"--dump", path}, &out, &errBuf)
	if code != 0 {
		t.Errorf("exit code = %d, want 0; stderr=%q", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "Page 1 of") {
		t.Errorf("expected dumped page on stdout, got %q", out.String())
	}
	if errBuf.Len() != 0 {
		t.Errorf("expected no stderr, got %q", errBuf.String())
	}
}

func TestRun_DumpUsesBookDefaultPageGeometry(t *testing.T) {
	content := strings.Repeat("x", book.DefaultPageWidth+1) + "\n"
	path := writeTempFile(t, "default-geometry.txt", content)
	expectedBook, err := book.NewBook(path, book.DefaultPageWidth, book.DefaultPageHeight)
	if err != nil {
		t.Fatalf("NewBook: %v", err)
	}
	want := renderDump(expectedBook, 0)

	var out, errBuf bytes.Buffer
	code := run([]string{"--dump", path}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q", code, errBuf.String())
	}
	if got := out.String(); got != want {
		t.Errorf("dump output does not use book defaults\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRun_DumpMissingFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"--dump", "/no/such/file/here.md"}, &out, &errBuf)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "Error:") {
		t.Errorf("expected error on stderr, got %q", errBuf.String())
	}
	if out.Len() != 0 {
		t.Errorf("expected no stdout on error, got %q", out.String())
	}
}

func TestRun_DumpWithCountLimitsOutput(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 200; i++ {
		sb.WriteString("Distinct line ")
		sb.WriteByte(byte('A' + i%26))
		sb.WriteString("\n")
	}
	path := writeTempFile(t, "long.md", sb.String())
	var out, errBuf bytes.Buffer
	code := run([]string{"--dump=1", path}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if strings.Contains(out.String(), "Page 2 of") {
		t.Error("--dump=1 should render only one page")
	}
	if !strings.Contains(out.String(), "Page 1 of") {
		t.Error("expected page 1 in output")
	}
}

func TestRun_DumpInvalidCount(t *testing.T) {
	path := writeTempFile(t, "doc.md", "# Title\n\nSome content here.\n")
	tests := []struct {
		name  string
		value string
	}{
		{name: "non-numeric", value: "abc"},
		{name: "numeric-prefix", value: "1abc"},
		{name: "empty", value: ""},
		{name: "negative", value: "-1"},
		{name: "zero", value: "0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := run([]string{"--dump=" + tt.value, path}, &out, &errBuf)

			if code == 0 {
				t.Errorf("exit code = %d, want nonzero", code)
			}
			if !strings.Contains(errBuf.String(), "Usage:") {
				t.Errorf("expected usage on stderr, got %q", errBuf.String())
			}
			if out.Len() != 0 {
				t.Errorf("expected no stdout on error, got %q", out.String())
			}
		})
	}
}

func TestRun_InteractiveLoadFailureExitsNonZero(t *testing.T) {
	missing := "/nonexistent/tui-reader-file.md"
	directory := t.TempDir()
	valid := writeTempFile(t, "ok.md", "# Hi\n\nThere.\n")

	tests := []struct {
		name string
		path string
		want int
	}{
		{name: "missing file", path: missing, want: 1},
		{name: "directory", path: directory, want: 1},
		{name: "valid file", path: valid, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			quitInteractive(t)
			var out, errBuf bytes.Buffer
			code := run([]string{tt.path}, &out, &errBuf)
			if code != tt.want {
				t.Fatalf("exit code = %d, want %d; stderr=%q stdout=%q", code, tt.want, errBuf.String(), out.String())
			}
			if errBuf.Len() != 0 {
				t.Fatalf("stderr = %q, want empty (load errors stay on the error screen)", errBuf.String())
			}
			if out.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", out.String())
			}
		})
	}
}

// quitInteractive runs the interactive program headless and sends q.
func quitInteractive(t *testing.T) {
	t.Helper()
	var in bytes.Buffer
	in.WriteString("q")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(func() {
		cancel()
		interactiveOptions = nil
	})
	interactiveOptions = []tea.ProgramOption{
		tea.WithInput(&in),
		tea.WithOutput(io.Discard),
		tea.WithoutRenderer(),
		tea.WithoutSignalHandler(),
		tea.WithContext(ctx),
	}
}

// small helpers to avoid importing strconv in assertions above
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func firstLine(s string) string {
	if idx := strings.IndexByte(s, '\n'); idx >= 0 {
		return s[:idx]
	}
	return s
}
