// was is where you were, as the head says it (outline.Was), in a lens that
// follows cur and so can go back there (walk).
func (l *lensing) was() []string {
	if !l.follows {
		return nil
	}
	return outline.Was(state.Read(l.prevf))
}
