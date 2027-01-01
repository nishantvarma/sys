// frame is that of the window of a number, or none. Both goroutines ask it.
func (x *window) frame(n int) frame {
	x.keys.Lock()
	defer x.keys.Unlock()
	return x.frames[C.Window(n)]
}
