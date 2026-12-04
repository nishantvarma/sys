// listen has wake called for each piece of news, which comes from the
// programs' own threads; a frame then takes it. The senders keep their
// channel: only what the frames read changes
func (v *window) listen(wake func()) {
	waiting := make(chan news, 64)
	v.news = waiting
	go func() {
		for e := range v.s.events {
			waiting <- e
			wake()
		}
	}()
}
