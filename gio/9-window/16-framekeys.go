// frameKeys are the frame's keys and what each does, as ` ? shows them
// (keyRows), in fm's order: under the prefix (chorded), the letters, then
// the rest by byte; then the keys named (input)
var frameKeys = [][2]string{
	{"` c", "a new terminal"},
	{"` o", "the next pane"},
	{"` t", "hide or show the panel"},
	{"` x", "close the terminal"},
	{"` !", "the tab alone, the others out of sight"},
	{"` \"", "a new terminal, under"},
	{"` %", "a new terminal, beside"},
	{"` 1 to 9", "that tab"},
	{"` ;", "the pane before"},
	{"` ?", "these keys"},
	{"` `", "a backtick"},
	{"` arrows", "the pane that way"},
	{"` tab", "the terminal before"},
	{"f1", "the slot alone, or the frame again"},
	{"f11", "full screen, or the window again"},
	{"f12", "hide or show the panel"},
}
