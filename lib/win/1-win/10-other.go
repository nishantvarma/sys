// Other is what is known of a window of another program that came by itself.
type Other struct {
	Title   string      // in one line
	Class   string      // the kind of it, by its program: Zathura
	Process int         // the program that made it, or 0
	Closes  bool        // it can be asked to close
	Away    bool        // it was iconified as it came
	For     int         // the slot of the window it is a dialog of, or 0
	Splash  bool        // it goes by itself, and takes no keys
	Size    image.Point // that it came with, or a dialog asks for since
}
