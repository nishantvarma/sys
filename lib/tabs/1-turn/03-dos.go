const (
	None  Do = iota
	List     // the frame's tabs, a line each
	Show     // the tab at Act.Tab of Act.Slot, with its slot shown
	New      // a terminal in the frame's panel, running Act.Run
	Close    // the tab in Act.Slot's place; the next takes it
	Split    // a terminal as New's, beside the one the panel shows
	Stack    // a terminal as New's, under the one the panel shows
	Join     // the tab at Act.Tab of Act.Slot, with the one it shows
	Break    // the tab in Act.Slot's place, alone in it again
)
