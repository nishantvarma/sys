// frame is the slot of a window that came by itself, a window of ours around
// it. The number that the caller has for both is that of the one in it.
type frame struct {
	w    C.Window
	told bool // the one in it takes the keys once it is told that it may
}
