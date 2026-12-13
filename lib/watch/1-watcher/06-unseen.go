// unseen is whether the tab this program runs in is out of sight, as the
// frame's host said it in the file said, the window's of kind unseen
// (`doc/design/state.md`): a line of the tabs that are, each by the process
// it started with, whose number every program in the tab has as its session.
func unseen(said string) bool {
	tab, _ := unix.Getsid(0)
	return slices.Contains(strings.Fields(state.Read(said)),
		strconv.Itoa(tab))
}
