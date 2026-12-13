// frame is a note read as panes. panel is its slot of terminals.
type frame struct {
	title, lead string
	slots       []*slot
	panel       *slot
	note, src   string
}
