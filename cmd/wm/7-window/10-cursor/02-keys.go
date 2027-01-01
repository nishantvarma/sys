// keys is whether what is typed now goes to program p.
func (v *window) keys(p *program) bool {
	return !v.away && cmp.Or(v.bottom, v.s.eye) == p
}
