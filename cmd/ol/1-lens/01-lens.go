// lens is one way to see the thing at cur (`doc/design/lens.md`). makes builds
// the tree a view draws, the word saying how it saw the thing, and the folders
// where a change to what it read shows (watch); or why it has none, with the
// root it would have had, where it knows it, as a git lens knows the top of a
// repository holding nothing to show (tree). keys are its own, tried before
// every lens's (bindings), and scope lights what they would take on a row
// (mark), nil for a lens whose keys take none. A typed lens reads the text as
// ed holds it unsaved, and the others the file as saved, as git does.
type lens struct {
	name  string
	makes func(t thing) (*outline.Node, string, []string, error)
	keys  []binding
	scope func(t *outline.Node, id string) *outline.Node
	typed bool
}
