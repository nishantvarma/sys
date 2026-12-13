type fm struct {
	t       *tty.Term
	cons    *os.File // a host's terminal for what fm runs
	ui      outline.View
	cwd     string
	last    string // where fm was before it last moved, for Tab
	alt     string // the place pinned with ', for Tab
	msg     string
	text    string // what the verb under way was said with (told)
	hit     string // the file a pending search line belongs to
	this    string // the file this window's cur is kept in
	said    string // what was last written there, so a still row is silent
	pos     map[string]string
	sel     map[string]bool
	clip    []string // copied, or cut, for p to put
	files   []entry
	idx     int
	from    string // the row last pressed, where a drag begins
	line    int // a content search's line, waiting for the next edit
	cutting bool
	kept    string // the file that holds sel, as fm last read or left it
	chose   string // sel as fm last said it there
	on      bool   // this pane has the eye, so the row is worth saying
	hidden  bool
	done    bool
	unsaved string // in a frame's slot, where ed names its unsaved work
	follows bool   // fm goes where cur is said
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
