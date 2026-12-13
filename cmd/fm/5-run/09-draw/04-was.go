// was is where you were, as the head says it (outline.Was), in an fm that
// follows cur and so can go back there (walk).
func (m *fm) was() []string {
	if !m.follows {
		return nil
	}
	return outline.Was(state.Read(m.path("prev")))
}
