// Package palette is the colours sys draws with: each role's colour and
// the terminal's 16, which the views, ed and gio's window paint by name
// (palette.Accent), and which a terminal draws through tty.Paint.
// Programs say kinds; the views give each kind a role; the palette gives
// each role its colour (`design/view:/Kinds, never looks/`). The palette
// is dark, or the one SYS_PALETTE names, read once as a program starts, as
// TERM is: studio -w -l starts the window light, its programs with it.
package palette

import "os"

// Ground is what the views draw on: "", the terminal's own, so that fm
// and ed stand on the same black as the shell beside them. The page's own
// ground is --bg; a ground the views paint is set here.
const Ground = ""

// palette is the colour of each role the views draw with, and the terminal's
// own 16, black to bright white, as st's config.h names them; each a colour as
// the page writes one, #rrggbb, which the terminal draws in 24-bit colour, and
// tmux passes on to a terminal that has it.
type palette struct {
	Panel, Fore, Soft, Rule, Accent, Plus, Minus, Quiet, Faint, Link,
	Bar, Gone, Back, Selection string
	ANSI [16]string
}

// dark is the palette by default: the page's tokens in their dark form, so
// that the terminal and the page read as one thing
// (`medium/page.html:/-- tokens --/`), seven a terminal needs that a page does
// not, and the 16 of the st here, which gio's terminal draws with
// (`gio/4-term/01-ansi.go`).
var dark = palette{
	Panel:     "#1a1a1a", // --panel: a card, raised off the ground
	Fore:      "#f8f8f2", // --fg: a name, the loudest thing; the caret
	Soft:      "#9e9e9e", // --dim: what is said about a thing
	Rule:      "#222222", // --line: a rule, a border, a key's chip
	Accent:    "#6aa2f2", // --accent: the cursor's edge, a folder
	Plus:      "#52b57c", // --plus: a program, a line added
	Minus:     "#ee665b", // --minus: a link gone, a line removed
	Quiet:     "#4a4a4a", // a separator, a count: there, and nearly not
	Faint:     "#707070", // marks and a picture's lines: the scaffolding
	Link:      "#5fb8c2", // a link
	Bar:       "#262626", // the cursor's row: a grey a step off the ground
	Gone:      "#a3504b", // where a broken link points
	Back:      "#121212", // the terminal's own ground, which Ground means
	Selection: "#4a4a4a", // the selection's ground
	ANSI: [16]string{
		"#121212", "#fd5e53", "#50c878", "#e6db74",
		"#318ce7", "#fd3f92", "#50d8d8", "#f8f8f2",
		"#262626", "#fd5e53", "#50c878", "#e6db74",
		"#318ce7", "#fd3f92", "#50d8d8", "#f8f8f2",
	},
}

// light is acme's palette, as plan9port's acme draws it: black on its pale
// yellow, the tag's pale blue for a card, its dark yellow for the
// selection, its border's yellow green for a rule, and its buttons' red
// and green; a folder black, as acme names it; the rest made to read on
// its yellow
var light = palette{
	Panel:     "#eaffff", // the tag's pale blue green
	Fore:      "#000000",
	Soft:      "#5b5b3c",
	Rule:      "#99994c", // the body's border, yellow green
	Accent:    "#000000", // a folder black, its slash says it
	Plus:      "#006600", // button 3, green
	Minus:     "#aa0000", // button 2, red
	Quiet:     "#c4c48c",
	Faint:     "#8c8c5e",
	Link:      "#006666",
	Bar:       "#f4f4c4",
	Gone:      "#993333",
	Back:      "#ffffea", // the body, pale yellow
	Selection: "#eeee9e", // the body's selection, dark yellow
	ANSI: [16]string{
		"#000000", "#aa0000", "#006600", "#806600",
		"#000099", "#880088", "#006666", "#aaaa88",
		"#555555", "#cc3333", "#338833", "#998800",
		"#3333cc", "#aa33aa", "#338888", "#ffffff",
	},
}

// palettes are the palettes by the name SYS_PALETTE gives them
var palettes = map[string]palette{"dark": dark, "light": light}

// chosen is the palette SYS_PALETTE names, read once as the palette
// starts; dark for none, or for a name there is no palette by
var chosen = func() palette {
	if p, ok := palettes[os.Getenv("SYS_PALETTE")]; ok {
		return p
	}
	return dark
}()

// The roles the views draw with, and the terminal's 16, are the chosen
// palette's, read once as the palette starts, before any package that keeps
// one, as view's looks does.
var (
	Panel     = chosen.Panel
	Fore      = chosen.Fore
	Soft      = chosen.Soft
	Rule      = chosen.Rule
	Accent    = chosen.Accent
	Plus      = chosen.Plus
	Minus     = chosen.Minus
	Quiet     = chosen.Quiet
	Faint     = chosen.Faint
	Link      = chosen.Link
	Bar       = chosen.Bar
	Gone      = chosen.Gone
	Back      = chosen.Back
	Selection = chosen.Selection
	ANSI      = chosen.ANSI
)
