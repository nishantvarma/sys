type fm struct {
	t       *tty.Term
	cons    *os.File // a host's terminal for what fm runs
	ui      outline.View
	cwd     string
	last    string // where fm was before it last moved, for Tab
	alt     string // the place pinned with ', for Tab
	msg     string
	hit     string // the file a pending search line belongs to
	this    string // the file this window's cur is kept in
	said    string // what was last written there, so a still row is silent
	pos     map[string]string
	sel     map[string]bool
	clip    []string
	files   []entry
	idx     int
	line    int // a content search's line, waiting for the next edit
	cutting bool
	on      bool // this pane has the eye, so the row is worth saying
	hidden  bool
	done    bool
	armed   string // the loss a key warned of, which it again takes (sure)
	unsaved string // in a frame's slot, where ed names its unsaved work
	follows bool   // -f: fm goes where cur is said
	heard   string // cur as fm last read it, following, or said it
	watcher *watch.Watcher
	stale   atomic.Bool // the folder may have changed: read it again
	// keys taken and folders read, which make a draw new, and what it
	// drew last
	keyed, reads int
	drew         string
	keys         map[string]*binding
	order        []*binding
}
