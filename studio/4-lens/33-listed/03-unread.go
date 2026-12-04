// unread is an entry named and not read yet (read): its node, and, for a
// folder, the folders it is in, from the top, itself the last, so that a
// link back to one is not followed round.
type unread struct {
	n  *outline.Node
	up []os.FileInfo
}
