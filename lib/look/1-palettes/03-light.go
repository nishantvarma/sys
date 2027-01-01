// light is plan9port's acme palette: black on pale yellow, the tag's pale
// blue for code, dark yellow for the selection, the border's yellow green
// for a rule, its purple blue for the frame with the eye, and the buttons'
// red and green. A folder is black, as in acme.
var light = palette{
	Panel:     "#eaffff", // the tag's pale blue green
	Fore:      "#000000",
	Soft:      "#5b5b3c",
	Rule:      "#99994c", // the body's border, yellow green
	Accent:    "#000000", // a folder is black; its slash says it is one
	Plus:      "#006600", // button 3, green
	Minus:     "#aa0000", // button 2, red
	Quiet:     "#c4c48c",
	Faint:     "#8c8c5e",
	Link:      "#006666",
	Bar:       "#f4f4c4",
	Gone:      "#993333",
	Back:      "#ffffea", // the body, pale yellow
	Selection: "#eeee9e", // the body's selection, dark yellow
	Focus:     "#8888cc", // acme's purple blue
	ANSI: [16]string{
		"#000000", "#aa0000", "#006600", "#806600",
		"#000099", "#880088", "#006666", "#aaaa88",
		"#555555", "#cc3333", "#338833", "#998800",
		"#3333cc", "#aa33aa", "#338888", "#ffffff",
	},
}
