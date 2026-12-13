// listen has wake called for each piece of news from the programs' own
// threads, which a frame then takes. The senders keep their channel; only the
// one the frames read changes.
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
