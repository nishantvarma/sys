// The host holds fr's frame. Each slot runs a program at the other end of
// a pipe speaking -s, or a shell in a terminal of the window's own (4-term).

// slot is a frame's slot as fr slots prints it. Panel marks the frame's
// panel (`doc/design/fr.md`), and Face fm's slot, whose end ends the frame.
type slot struct {
	Name   string
	Weight int
	Run    string
	Kids   []slot
	Tabs   []slot
	Panel  bool
	Face   bool
}
