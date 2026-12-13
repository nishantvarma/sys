type fm struct {
	ui   outline.View
	t    *tty.Term // the terminal, nil down a pipe
	cons *os.File  // a host's terminal for what fm runs

	cwd    string
	files  []entry
	idx    int               // the row the cursor is on
	pos    map[string]string // the row each folder was left on
	last   string            // where fm was before it last moved, for Tab
	alt    string            // the place pinned with ', for Tab
	hidden bool

	sel     map[string]bool
	from    string   // the row last pressed, where a drag begins
	clip    []string // copied, or cut, for p to put
	cutting bool
	hit     string // the file a pending search line belongs to
	line    int    // a content search's line, waiting for the next edit

	win     string // the window whose state this is (path)
	on      bool   // this pane has the eye, so the row is worth saying
	follows bool   // fm goes where cur is said
	said    string // what was last written there, so a still row is silent
	heard   string // cur as fm last read it, following, or said it
	kept    string // the file that holds sel, as fm last read or left it
	chose   string // sel as fm last said it there
	unsaved string // in a frame's slot, where ed names its unsaved work

	msg     string
	text    string // what the verb under way was said with (told)
	done    bool
	watcher *watch.Watcher
	stale   atomic.Bool // the folder may have changed: read it again
}
