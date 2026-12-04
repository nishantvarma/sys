type window struct {
	s     *studio
	news  <-chan news // what the next frame takes
	frame bool        // the studio's frame, else one pane
	text  *typeface
	// the runs' pictures the last frame drew, and this one's, so that a
	// frame makes only what is new and keeps two frames' worth
	pictures, drawn map[look]paint.ImageOp
	tag             int // what events are addressed to

	focused bool
	view    gioapp.ViewEvent // the window as its window system has it
	hits    []hit            // where each pane was drawn last, for a click
	bars    []barHit         // where each slot's bar was, for a click
	held    *pane            // where the left button went down, for a drag
	over    *pane            // the pane the pointer was in, for a crossing
	chord   bool             // ` was typed: the next key says what
	help    bool             // ` ? shows the frame's keys, over it
	eyed    *pane            // the pane with the eye at the last frame
	was     *pane            // the one with it before, for ` ;
	buttons pointer.Buttons  // held, as the last pointer event had them
}
