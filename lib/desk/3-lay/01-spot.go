// Spot is a line as a desk has it, at any depth, and what runs for it. One
// that has names, or stands on the desk, is a group: it has a tag, and Kids
// are its tabs, which are spots again. The desk itself is the group of all.
type Spot struct {
	Line  *Line
	Run   Run
	In    *Spot // the group that has it
	Kids  []*Spot
	At    Place  // where it shows, if it does; and of the desk its tag
	Hand  bool   // the hand placed it, and it lies over the others
	Shape *Part  // what its tabs are poured into
	Edges []Edge // what the hand sizes by, of all that is poured there
}
