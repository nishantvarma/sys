// dark is the default: the page's tokens in their dark form, so that the
// terminal and the page read as one (~/src/shelf/page.html, -- tokens --);
// seven colours a terminal needs that a page does not; and the 16 of st,
// which gio's terminal draws with (`cmd/gio/4-term/01-ansi.go`).
var dark = palette{
	Panel:     "#1a1a1a", // --panel: a card, raised off the ground
	Fore:      "#f8f8f2", // --fg: a name, the loudest thing; the caret
	Soft:      "#9e9e9e", // --dim: what is said about a thing
	Rule:      "#222222", // --line: a rule, a border, a key's chip
	Accent:    "#6aa2f2", // --accent: the cursor's edge, a folder
	Plus:      "#52b57c", // --plus: a program, a line added
	Minus:     "#ee665b", // --minus: a link gone, a line removed
	Quiet:     "#4a4a4a", // a separator, a count: just visible
	Faint:     "#707070", // marks and a picture's lines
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
