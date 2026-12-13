// Rang is whether the program rang the bell since it was last asked.
func (t *Term) Rang() bool {
	r := t.rang
	t.rang = false
	return r
}
