// unseen is whether this program is out of sight, as what shows the desk said
// it in the file said, the window's of kind unseen (`doc/design/state.md`): a
// line of those that are, each by the process it started with, whose number
// all that this started have as their session.
func unseen(said string) bool {
	id, _ := unix.Getsid(0)
	return slices.Contains(strings.Fields(state.Read(said)),
		strconv.Itoa(id))
}
