// was is where you were, as the head says it (tree.Was), in a lens that
// follows cur and so can go back there (walk).
func (l *lensing) was() []string {
	if !l.follows {
		return nil
	}
	return tree.Was(state.Read(l.prevf))
}
