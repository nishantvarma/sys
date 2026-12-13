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
	// the last f t F T, for ; and , to find again; r 0 is none yet
	found struct {
		r             rune
		forward, till bool
	}
	msg   string
	count int  // a pending count; 0 is none
	armed bool // q was pressed once on an unsaved buffer
	done  bool
	// the insert under way is one . cannot type again: the mouse dragged
	// in it, or an undo or a redo was done in it
	unkept bool
	// the insert under way owes a snapshot, which its first edit takes
	// (pay)
	owed  bool
	typed []tty.Key // keys read since normal mode was last idle
	again []tty.Key // the last typed that changed the text: what . types
	fed   []tty.Key // what . put back, read ahead of the view
	seen  int       // b.edits when normal mode was last idle

	curf   string // the cur file, or empty when ed does not chase
	chased string // cur as ed last chased it
	held   bool   // cur names another file, and an unsaved buffer waits

	// in a frame's slot: the window's unsaved file, which names ed's file
	// while unsaved (mark), and its text file, which holds the text for
	// the lens (share). Both are empty outside a frame.
	unsaved string
	marked  bool
	text    string
	shared  [32]byte // the sum of what the text file holds
	slot    string   // the frame's slot ed runs in, which l is told
}
