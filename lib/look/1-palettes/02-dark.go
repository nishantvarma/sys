// dark is the default: the colours sys draws with, and the 16 of st, which the
// window's terminal draws with (`cmd/wm/4-term/04-colours/04-ansi.go`).
var dark = palette{
	Panel:     "#1a1a1a", // the ground of code and its like
	Fore:      "#f8f8f2", // a name, the loudest thing; the caret
	Soft:      "#9e9e9e", // what is said about a thing
	Rule:      "#222222", // a rule, a chosen row's ground
	Accent:    "#6aa2f2", // the cursor's edge, a folder
	Plus:      "#52b57c", // a program, a line added
	Minus:     "#ee665b", // a link gone, a line removed
	Quiet:     "#4a4a4a", // a separator, a count: just visible
	Faint:     "#707070", // marks, a picture, the group before
	Link:      "#5fb8c2", // a link
	Bar:       "#262626", // cursor's row, a name's ground, a frame
	Gone:      "#a3504b", // where a broken link points
	Back:      "#121212", // the terminal's own ground, which Ground means
	Selection: "#4a4a4a", // the selection's ground
	Focus:     "#4f7ab8", // the frame of the group with the eye
	ANSI: [16]string{
		"#121212", "#fd5e53", "#50c878", "#e6db74",
		"#318ce7", "#fd3f92", "#50d8d8", "#f8f8f2",
		"#262626", "#fd5e53", "#50c878", "#e6db74",
		"#318ce7", "#fd3f92", "#50d8d8", "#f8f8f2",
	},
}
