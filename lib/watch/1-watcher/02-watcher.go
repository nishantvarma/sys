// Watcher says on On when a file changes in the folders it watches: the
// fixed ones it was made on, and those it follows, which a program moves
// as it goes. One change can come as several values on On, and a burst as
// one.
type Watcher struct {
	On      <-chan struct{}
	fd      int
	fixed   map[int]bool // the fixed folders' watches, by descriptor
	dirs    []string     // the folders followed
	follows map[int]bool // their watches, but a fixed folder's
}
