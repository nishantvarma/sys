package tty

import (
	"os"
	"regexp"
	"testing"
)

// The palette is the page's tokens in their dark form.
func TestPalette(t *testing.T) {
	b, err := os.ReadFile("../medium/page.html")
	if err != nil {
		t.Fatal(err)
	}
	tok := regexp.MustCompile(
		`--([a-z]+): light-dark\(#[0-9a-f]{6}, (#[0-9a-f]{6})\)`)
	dark := map[string]string{}
	for _, m := range tok.FindAllStringSubmatch(string(b), -1) {
		dark[m[1]] = m[2]
	}
	for _, c := range []struct{ token, ours string }{
		{"panel", Panel},
		{"fg", Fore},
		{"dim", Soft},
		{"line", Rule},
		{"accent", Accent},
		{"plus", Plus},
		{"minus", Minus},
	} {
		if dark[c.token] != c.ours {
			t.Errorf("--%s: the page's %q, ours %q", c.token,
				dark[c.token], c.ours)
		}
	}
}

// A look is one SGR, in 24-bit colour, ended with the text: no column.
func TestPaint(t *testing.T) {
	const hit = "sh/o:24"
	colours := "38;2;106;162;242;48;2;28;42;61m" // the accent on the bar
	for _, c := range []struct{ got, want string }{
		{Paint(hit, Accent, Bar, true),
			"\x1b[0;1;" + colours + hit + "\x1b[0m"},
		{Underline(hit, Accent, Bar, false),
			"\x1b[0;4;" + colours + hit + "\x1b[0m"},
		{Paint(hit, "", Ground, false), "\x1b[0m" + hit + "\x1b[0m"},
	} {
		if c.got != c.want || Width(c.got) != len(hit) {
			t.Errorf("%q, %d columns; want %q, %d", c.got,
				Width(c.got), c.want, len(hit))
		}
	}
}
