// window is the desktop window, which draws a fr and takes its input.
type window struct {
	s     *fr
	news  <-chan news // what the next frame takes
	text  *typeface
	// pictures holds the last frame's runs' pictures and drawn this
	// frame's, so a frame makes only what is new
	pictures, drawn map[look]paint.ImageOp
	tag             int

	focused bool
	away    bool             // another window has the keys
	struck  time.Time        // the last key, or the eye's last move (dark)
	view    gioapp.ViewEvent // gio's, for the window's id on X11 (7-x11)
	hits    []hit            // where each pane was drawn last, for a click
	bars    []barHit         // where each slot's bar was, for a click
	held    *pane            // where the left button went down, for a drag
	from    image.Point      // the cell it went down on
	pressed time.Duration    // when it did, for a double click (again)
	dragged bool             // it has left that cell since
	at      image.Point      // where the pointer was, for a crossing
	chord   bool             // ` was typed: the next key says what to do
	help    bool             // ` ? is showing the frame's keys over it
	eyed    *pane            // the pane with the eye at the last frame
	was     *pane            // the pane with the eye before, for ` ;
	took    *taken           // the word clicked, till a key or a press
	buttons pointer.Buttons  // those held, as of the last pointer event
	clip    string           // what the frame puts on the clipboard
}
