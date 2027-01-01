// Term is a terminal: st's two screens, the one shown and the other, its
// cursor, and what the program set in it.
type Term struct {
	in         io.Writer // what the program reads (send)
	cols, rows int
	lines, alt [][]Cell
	hist       [][]Cell // the rows gone off the main screen's top (keep)
	gone       int      // how many rows ever went there, dropped ones too
	back       int      // how many rows back the view is, 0 live (Scroll)
	c          cursor
	saved      [2]cursor // DECSC's, one a screen
	top, bot   int       // the scroll region, its first and last line
	mode       mode
	esc        esc
	csi        csi
	trantbl    [4]charset // G0 to G3
	charset    int        // the one shown, shifted to by SO and SI
	icharset   int        // the one ESC ( and its kin set
	tabs       []bool
	lastc      rune     // the last printed, for REP; 0 after a control
	cut        []byte   // a rune the end of a Write cut, for the next
	shape      int      // the cursor's, DECSCUSR's
	rang       bool     // a bell came since Rang was asked
	str        []rune   // a string's runes, the first of them, as it comes
	told       []string // what a shell said since Told was asked
	buttons    int      // the mouse's held, a bit each from button 1
	ox, oy     int      // where the mouse was last said to be
}
