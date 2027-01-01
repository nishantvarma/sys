// Desk is the text of a desk, and the names that all desks share: the shapes
// that have a name, and the kinds; and which first words run (sentence).
type Desk struct {
	*Names
	shared *Names
	runs   map[string]bool
	Known
}
