// shape is how a cursor looks, none where there is none. hollow is any of them
// in a pane that keys do not go to (shaped).
type shape int

const (
	none shape = iota
	beam
	block
	under
	hollow
)
