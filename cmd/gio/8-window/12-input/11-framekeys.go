// frameKeys are the frame's keys as ` ? shows them (keyRows), in fm's order:
// those under the prefix (chorded), letters first and the rest by byte, then
// those without it (input), by name.
var frameKeys = [][2]string{
	{"` c", "a new terminal"},
	{"` k", "clear the terminal"},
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
	{"ctrl-shift-c", "copy what a drag marked in a terminal"},
	{"ctrl-shift-v", "paste into a terminal"},
	{"f1", "the slot alone, or the frame again"},
	{"f11", "full screen, or the window again"},
	{"f12", "hide or show the panel"},
}
