// Told is what a shell said of its commands since it was last asked: C as one
// began, and D;1 as it ended, with its exit.
func (t *Term) Told() []string {
	told := t.told
	t.told = nil
	return told
}
