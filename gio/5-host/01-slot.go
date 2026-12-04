// the host: studio's frame, its slots each a program at the other end of a
// pipe speaking -s, with a console behind its view for what it runs, or a
// shell in a terminal of the window's own (4-term); or one pane, at the
// end of this program's own pipe, as window is

// slot is a frame's slot as `studio slots` says it: its name, its weight
// among the slots beside it, what runs there, none for a shell, the slots
// it splits into, the other way, its tabs, when it has more than one, the
// first the one it shows, and whether it is the frame's panel, the
// terminals across its bottom (`design/lens`), or its face, fm's, whose
// end ends the frame
type slot struct {
	Name   string
	Weight int
	Run    string
	Kids   []slot
	Tabs   []slot
	Panel  bool
	Face   bool
}
