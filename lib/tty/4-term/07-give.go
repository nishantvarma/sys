// give undoes what take did, but for the alt screen, which a child writes on
// too (Suspend).
func (t *Term) give() {
	for _, m := range t.modes {
		t.Write(m.off)
	}
	t.Write(Cnorm)
}
