const (
	None  Do = iota
	List     // the frame's tabs, a line each
	Show     // the tab at Act.Tab of Act.Slot, with its slot shown
	Bring    // the same, but the eye stays where it is
	New      // a terminal in the frame's panel, running Act.Run
	Start    // the same, out of sight
	Close    // the tab at Act.Tab of Act.Slot; the next takes its place
	Split    // a terminal as New's, beside the one the panel shows
	Stack    // a terminal as New's, under the one the panel shows
	Join     // the tab at Act.Tab of Act.Slot, with the one it shows
	Break    // the tab at Act.Tab of Act.Slot, alone in it
)
