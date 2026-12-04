type editor struct {
	t     *tty.Term
	ui    outline.View // what shows ed and takes its keys: the terminal
	b     *buffer
	caret sel
	ext   bool
	// the selection before the last jump, or the last one let go, for '
	// to bring back
	before sel
	goal   int // sought column: verticals aim at it, head writes record it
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
	count int  // a pending numeric prefix; 0 means none, i.e. once
	armed bool // a dirty-quit was requested once
	done  bool
	// the insert under way is no change . can type again: the mouse
	// dragged in it, or an undo or a redo was done in it
	unkept bool
	// the insert under way owes a snapshot, which its first edit takes
	// (pay)
	owed  bool
	typed []tty.Key // keys read since normal mode was last idle
	again []tty.Key // the last typed that changed the text: what . types
	fed   []tty.Key // what . put back, read ahead of the view
	seen  int       // b.edits at that idle

	// with -f, ed chases cur (see chase)
	curf   string // the cur file; empty, ed does not chase
	chased string // cur as ed last chased it
	held   bool   // cur names another file, and an unsaved buffer waits

	// in a frame's slot, the window's unsaved file, which names ed's
	// file while it is unsaved (mark), and its text file, which holds
	// the text then, for the lens (share); empty outside a frame
	unsaved string
	marked  bool // the unsaved file names ed's
	text    string
	shared  [32]byte // the sum of what the text file holds
	slot    string   // the frame's slot ed runs in, which l is told
}
