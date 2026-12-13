const (
	// modemouse is any of the modes a program takes the mouse in.
	modemouse = modemousebtn | modemousemotion | modemousex10 |
		modemousemany
	// termmodes are st's term.mode, which a reset resets; the window's
	// stay as they were.
	termmodes = modewrap | modeinsert | modealtscreen | modecrlf |
		modeecho | modeutf8
)
