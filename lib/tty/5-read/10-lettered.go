// lettered is the keys a CSI or SS3 final byte names. numbered is those a
// number before ~ names, as xterm, rxvt and the console number them.
var (
	lettered = map[byte]string{'A': KUp, 'B': KDown, 'C': KRight,
		'D': KLeft, 'H': KHome, 'F': KEnd}
	numbered = map[string]string{"1": KHome, "7": KHome, "3": KDel,
		"4": KEnd, "8": KEnd, "5": KPgUp, "6": KPgDn}
)
