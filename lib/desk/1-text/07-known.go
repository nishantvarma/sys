// Known is what no text says, and a host does: the room that groups stand in,
// which has place for all till one is laid (Lay); that the desk is Flat, where
// a host can show no more, as tmux, so that there each group is poured but
// those away, one with a place by hand or a + too, with a letter between two
// and nothing else; the runs that had the eye, the last first; and By, for a
// tab or a group that was put away as another was shown in its place, that
// other, each by its path. A host keeps that for the next text (Heirs).
type Known struct {
	Room Place
	Flat bool
	Eyed []Run
	By   map[string]string
}
