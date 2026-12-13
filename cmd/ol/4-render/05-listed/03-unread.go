// unread is an entry named and not read yet (read). For a folder, up is the
// folders it is in, from the top, itself last, so that a link back to one is
// not followed round.
type unread struct {
	n  *outline.Node
	up []os.FileInfo
}
