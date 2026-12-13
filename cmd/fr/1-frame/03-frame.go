// frame is a note read as panes. panel is its slot of terminals.
type frame struct {
	slots []*slot
	panel *slot
	note  string
}
