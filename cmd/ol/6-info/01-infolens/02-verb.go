// verb is a row of c -v (`sh/c:/print the verbs of that kind/`): what can be
// done to a thing of a kind, by its key and its name, whether it asks first,
// and look, the lens it turns to, or - for one that turns to none.
type verb struct {
	kind, key  string
	asks       bool
	name, look string
}
