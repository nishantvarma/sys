// The desk of window @5 is a session of its own, fr-5. Its first window is @5,
// which your session shows too, and each other holds a name that is out of
// sight. No process of fr stays: each word looks at that (hostOf), changes the
// text, and pours it (pour).

// host is a desk as tmux has it: its window, the room there in letters, the
// layout this was given last, and the folder it was opened in; the panes,
// those in sight first and in their order; which are out of sight, as that was
// noted last (note); and its text now, and as it was shown last.
type host struct {
	id, layout, dir string
	w, h            int
	panes           []*pane
	unseen          []string
	desk, was       *desk.Desk
	// so it does as it is poured, and stays is the eye where it is
	ends, zooms, stays bool
}
