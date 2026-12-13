// Wake has ReadKey return as a resize does, from any goroutine, so a
// program blocked on keys can draw what changed. Like the resize
// forwarder, it touches only the self-pipe.
func (t *Term) Wake() {
	if t.wake != nil {
		t.wake.Write([]byte{woken})
	}
}
