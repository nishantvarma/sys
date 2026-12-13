type editor struct {
	t     *tty.Term
	ui    outline.View
	b     *buffer
	caret sel
	ext   bool
	// the selection ' brings back: the one before the last jump, or the
	// last one let go
	before sel
	goal   int // the column j and k aim for; other moves set it
	mode   mode
	nor    mode
	ins    mode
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
	owed  bool
	recording bool      // between Q and Q, which are one change (record)
	typed     []tty.Key // keys read since normal mode was last idle
	again     []tty.Key // the last typed that changed the text (repeat)
	noun      []tty.Key // the keys that selected what is selected (learn)
	on        []tty.Key // the noun again was said of, for . to say too
	stood     sel       // the caret as learn last saw it
	fed       []tty.Key // what . put back, read ahead of the view
	seen      int       // b.edits when normal mode was last idle
	drew      []drawn   // the lines as drawn last (plain)

	curf   string // the cur file, or empty when ed does not chase
	chased string // cur as ed last chased it
	picked sel    // the selection as mean last saw it
	meant  bool   // cur is what is selected (mean)
	held   bool   // cur names another file, and an unsaved buffer waits

	// in a frame's slot: the window's unsaved file, which names ed's file
	// while unsaved (mark), and its text file, which holds the text for
	// the lens (share). Both are empty outside a frame.
	unsaved string
	marked  bool
	text    string
	shared  [32]byte // the sum of what the text file holds
	slot    string   // the frame's slot ed runs in, which fr is told
}
