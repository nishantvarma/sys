package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "sys/lib/char"
)

// page is what a block of the language's page says is said, a sentence after
// "$ " and under it the answer (`doc/design/language.md:/## Say it/`).
func page(t *testing.T, nth int) string {
	b, err := os.ReadFile("../../../doc/design/language.md")
	if err != nil {
		t.Fatal(err)
	}
	_, say, _ := strings.Cut(string(b), "## Say it")
	return strings.Trim(strings.Split(say, "```")[2*nth+1], NL) + NL
}

// retold is a page once each of its sentences is said, in its order.
func retold(page string, say func(string) string) (out string) {
	for _, l := range strings.SplitAfter(page, NL) {
		if s, ok := strings.CutPrefix(l, "$ "); ok {
			out += l + say(strings.TrimSpace(s))
		}
	}
	return out
}

// TestPage: what the language's page shows is what is said, letter for letter,
// of a text, in the folder where the page is, and of a desk.
func TestPage(t *testing.T) {
	m := planned(t)
	os.WriteFile(filepath.Join(m.work, "plan.md"), []byte(plan), 0o644)
	want := strings.ReplaceAll(page(t, 0), "/home/ann", m.work)
	same(t, "a text", retold(want, func(s string) string {
		out, _ := m.command("bash", "-c", s).CombinedOutput()
		return string(out)
	}), want)

	h := hosted(t)
	scripts(t, h.bin, "X", "c", "carry", "each", "lens", "nouns", "p", "r",
		"running", "t", "take", "unsaved", "written", "x")
	lay, _ := filepath.Abs("../../../bin/lay")
	os.Symlink(lay, filepath.Join(h.bin, "lay"))
	h.open(work)
	want = page(t, 1)
	same(t, "a desk", retold(want, h.say), want)
}
