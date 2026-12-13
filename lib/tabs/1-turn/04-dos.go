const (
	None Do = iota
	List    // the frame's tabs are said (Listed)

	// what is done to the tabs at Act.Tabs of Act.Slot, one but for Only
	Go    // it is in its slot's place, the slot in sight, the eye there
	Show  // the same, but the eye stays where it is
	Only  // they are in sight, and no others of the slot
	Close // it is gone, and the next takes its place

	// a terminal made, running Act.Run
	New   // in the panel's place
	Split // beside those the panel shows
	Stack // under those the panel shows
	Start // out of sight
)
