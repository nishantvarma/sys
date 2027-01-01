type editor struct {
	t     *tty.Term
	ui    tree.View
	b     *buffer
	caret sel
	ext   bool
	// the selection ' brings back: the one before the last jump, or the
	// last one let go
	before sel
	goal   int // the column j and k aim for; other moves set it
	mode   mode
	reg    []rune
	pat    string
	word   bool // pat is a word, found only whole (searchSel)
	// the last f t F T, for ; and , to find again; r 0 is none yet
	found struct {
		r             rune
		forward, till bool
	}
	msg   string
	count int // a pending count; 0 is none
	done  bool
	// the insert under way is one . cannot type again: the mouse dragged
	// in it, or an undo or a redo was done in it
	unkept bool
	// the insert under way owes a snapshot, which its first edit takes
	// (pay)
	owed      bool
	recording bool      // between Q and Q, which are one change (record)
	typed     []tty.Key // keys read since normal mode was last idle
	again     []tty.Key // the last typed that changed the text (repeat)
	noun      []tty.Key // the keys that selected what is selected (learn)
	on        []tty.Key // the noun again was said of, for . to say too
	stood     sel       // the caret as learn last saw it
	fed       []tty.Key // what . put back, read ahead of the view
	seen      int       // b.edits when normal mode was last idle
	drew      []drawn   // the lines as drawn last (plain)

	win      string // the window whose state this is
	curf     string // the cur file, or empty when ed follows none
	followed string // cur as ed last followed it
	picked   sel    // the selection as mean last saw it
	meant    bool   // cur is what is selected (mean)
	held     bool   // cur names another file, and an unsaved buffer waits

	name string // the desk's name that ed runs as, empty for none
	// on a desk, while unsaved: where the text is, for the lens to read,
	// and others to know by that ed holds it (mark), and the sum of what
	// is there (share)
	text   string
	shared [32]byte
	losing sync.Mutex // a hang-up ends the loop too, and each loses it
}
