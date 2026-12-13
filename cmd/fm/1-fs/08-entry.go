type entry struct {
	name string
	path string
	dir  bool
	link bool
	bad  bool // symlink with a missing target
	exec bool
	size int64
	mod  time.Time
}
