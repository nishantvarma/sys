// commit is a history row with its whole hash and its parents', as lanes and
// uncommitted need them.
type commit struct {
	n       *outline.Node
	hash    string
	parents []string
}
