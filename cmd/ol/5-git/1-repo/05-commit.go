// commit is a row of hist with its whole hash and its parents', as lanes and
// uncommitted need them.
type commit struct {
	n       *tree.Node
	hash    string
	parents []string
}
