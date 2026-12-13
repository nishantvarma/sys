// Pending reports whether a decoded key is already waiting, so a caller
// can skip a draw during a burst (a paste, a held key) and draw when the
// queue is dry.
func (t *Term) Pending() bool { return len(t.queue) > 0 }
