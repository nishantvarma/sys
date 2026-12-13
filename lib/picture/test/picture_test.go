package picture_test

import (
	"strings"
	"testing"

	"sys/lib/outline"
	"sys/lib/picture"
)

// pair is two lanes, a box in each, and the message down between them,
// which carries a word.
const pair = "sys\nyou\n  act\n    → verbs  a word\nsurface\n  verbs\n"

// arch is a system as a picture: three boxes, one holding one, messages
// across and down from them, and a bar.
const arch = `sys
work
  fm
    → ed  a file
    → lens  the thing at its cursor
    → cur  its row, as it moves
  ed
    → cur  its line
  lens
    reader
      → cur  a part
meaning
  cur
tree  files, down to a note's parts
`

// laid is src read as a note, as fm reads one, and laid out.
func laid(t *testing.T, src string) *picture.Picture {
	t.Helper()
	f, err := picture.New(outline.Text(strings.NewReader(src), "note"))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// TestPictured: a note is a picture by a message under a box past its
// head, whether or not a box takes it, for TestBroken's error says when
// none does; a message under its head, or under no box, as a line of
// prose may start with →, makes none.
func TestPictured(t *testing.T) {
	for _, c := range []struct {
		src  string
		want bool
	}{
		{pair, true},
		{"sys\n  → verbs\nyou\n  act\n", false},
		{"sys\nyou\n  act\n", false},
		{"sys\n→ verbs\nsurface\n  verbs\n", false},
		{"sys\nyou\n  act\n    → verbs\n", true},
	} {
		items := outline.Text(strings.NewReader(c.src), "note")
		if got := picture.Pictured(items); got != c.want {
			t.Errorf("%q: Pictured %v, want %v", c.src, got,
				c.want)
		}
	}
}

// TestBroken: a message no box can take is an error at its own line.
func TestBroken(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"sys\nyou\n  → verbs\n",
			"note:3: → verbs: no box by that name"},
		{"sys\nyou\n  verbs\nsurface\n  verbs\n  → verbs\n",
			"note:6: → verbs: 2 boxes by that name"},
		{"sys\n→ you\nyou\n", "note:2: → you: under no box"},
		{"sys\nyou\n  act\n    → you\n",
			"note:4: → you: one box holds the other"},
	} {
		note := outline.Text(strings.NewReader(c.src), "note")
		_, err := picture.New(note)
		if err == nil || err.Error() != c.want {
			t.Errorf("%q: %v, want %s", c.src, err, c.want)
		}
	}
}

// TestRunes: a picture in cells, each message's word clear of all drawn.
func TestRunes(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{pair, `
          ╭───────╮
you       │  act  │
          ╰───┬───╯
              │
              │
              │ a word
              │
              ▼
          ╭───────╮
surface   │ verbs │
          ╰───────╯
`},
		// two lines leave by one cell, its ┬ kept
		{"sys\nyou\n  act\n    → verbs\n    → cur\n" +
			"surface\n  verbs\nmeaning\n  cur\n", `
          ╭───────╮
you       │  act  │
          ╰───┬───╯
              │
              │
              │
              │
              ▼
          ╭───┼───╮
surface   │ verbs │
          ╰───┼───╯
              │
              │
              ▼
          ╭───────╮
meaning   │  cur  │
          ╰───────╯
`},
		// a word past the left edge moves all right, the labels kept
		{"sys\nyou\n  act  keys, and the word\n" +
			"    → verbs  the word a click is on\n" +
			"    → verbs  a word\n" +
			"surface\n  verbs  c, p and p -a\n", `
                ╭────────────────────╮
you             │         act        │
                │ keys, and the word │
                ╰──────┬──────┬──────╯
                       │      │
                       │      │
the word a click is on │      │ a word
                       │      │
                       ▼      ▼
                ╭────────────────────╮
surface         │        verbs       │
                │    c, p and p -a   │
                ╰────────────────────╯
`},
		// a word that would stand on another goes below its line
		{arch, `
          ╭────╮                           ╭────╮  ╭──────────╮
work      │ fm │                           │ ed │  │ lens     │
          │    │           a file          │    │  │╭────────╮│
          │    ├──────────────────────────▶┼────┼─▶││ reader ││
          │    │    the thing at its cursor│    │  │╰────┬───╯│
          ╰──┬─╯                           ╰──┬─╯  ╰─────┼────╯
             │                                │          │
             │                                │          │
             │ its row, as it moves           │ its line │ a part
             │                                │          │
             ▼                                ▼          ▼
          ╭───────────────────────────────────────────────────╮
meaning   │                        cur                        │
          ╰───────────────────────────────────────────────────╯


         ╭─────────────────────────────────────────────────────╮
tree     │            files, down to a note's parts            │
         ╰─────────────────────────────────────────────────────╯`},
	} {
		got := strings.Join(laid(t, c.src).Runes(), "\n")
		if got != c.want {
			t.Errorf("runes:\n%s\nwant:\n%s", got, c.want)
		}
	}
}

// TestAt: a cell names the word on it, else the innermost box, else none.
func TestAt(t *testing.T) {
	for _, c := range []struct {
		src  string
		x, y int
		want string
	}{
		{pair, 13, 2, "note:3"},
		{pair, 10, 1, "note:3"},
		{pair, 9, 2, "note:2"},
		{pair, 16, 6, "note:4"},
		{pair, 21, 6, "note:4"},
		{pair, 14, 5, ""},
		{pair, 0, 2, ""},
		{pair, 40, 40, ""},
		{arch, 27, 3, "note:4"},
		{arch, 20, 5, "note:5"},
		{arch, 15, 9, "note:6"},
		{arch, 48, 9, "note:8"},
		{arch, 59, 9, "note:11"},
	} {
		if got := laid(t, c.src).At(c.x, c.y); got != c.want {
			t.Errorf("%d,%d: %q, want %q", c.x, c.y, got, c.want)
		}
	}
}

// TestSVG: pair on a page, each box and word a group with its address.
func TestSVG(t *testing.T) {
	want := `<svg class="picture" viewBox="0 0 184 234" width="184"` +
		` height="234" role="img" aria-label="sys">
<text class="lane" x="0" y="45" text-anchor="start">you</text>
<g data-id="note:2">
<rect class="ground" x="76" y="9" width="80" height="72" rx="6"/>
<g data-id="note:3">
<rect class="raised" x="84" y="27" width="64" height="36" rx="6"/>
<text class="label" x="116" y="45" text-anchor="middle">act</text>
</g>
</g>
<text class="lane" x="0" y="189" text-anchor="start">surface</text>
<g data-id="note:5">
<rect class="ground" x="76" y="153" width="80" height="72" rx="6"/>
<g data-id="note:6">
<rect class="raised" x="84" y="171" width="64" height="36" rx="6"/>
<text class="label" x="116" y="189" text-anchor="middle">verbs</text>
</g>
</g>
<path class="msg" d="M116 63L116 165"/>
<path class="head" d="M116 171L112.5 164L119.5 164Z"/>
<g data-id="note:4">
<text class="said" x="124" y="117" text-anchor="start">a word</text>
</g>
</svg>`
	if got := laid(t, pair).SVG(); got != want {
		t.Errorf("svg:\n%s\nwant:\n%s", got, want)
	}
}
