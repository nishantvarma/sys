// Act is a word's ask of a host: what to do, to which slot and tab, and
// what a new terminal runs, a shell for none.
type Act struct {
	Do   Do
	Slot string
	Tab  int
	Run  []string
}
