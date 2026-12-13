// Act is a word's ask of a host: what to do, to which tabs of a slot, and what
// a new terminal runs, a shell for none.
type Act struct {
	Do   Do
	Slot string
	Tabs []int
	Run  []string
}
