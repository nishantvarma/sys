// patience is how long X holds the keys or the mouse for an answer.
const patience = time.Second / 2

// holds notes that X may hold what comes after time t until we say (Heard).
// The caller may have a lock or a disk to wait for first, and nobody is to be
// without a keyboard for that: after a while X goes on by itself, a press in a
// slot goes to the program there, and only ` is heard first.
func (x *window) holds(t C.Time, inSlot bool) {
	x.keys.Lock()
	defer x.keys.Unlock()
	x.waits = append(x.waits, t)
	time.AfterFunc(patience, func() {
		x.keys.Lock()
		defer x.keys.Unlock()
		if !slices.Contains(x.waits, t) {
			return
		}
		if x.all {
			x.all = false
			x.catch()
		}
		x.goOn(t, inSlot)
	})
}
