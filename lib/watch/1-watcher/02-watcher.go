// Watcher wakes a program as a file changes in the folders it watches: the
// fixed ones it was made on, and those it follows, which the program moves as
// it goes.
type Watcher struct {
	fd      int
	fixed   map[int]bool // the fixed folders' watches, by descriptor
	dirs    []string     // the folders followed
	follows map[int]bool // their watches, but a fixed folder's
}
