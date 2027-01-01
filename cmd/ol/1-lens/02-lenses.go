// lenses are the ways to see a thing, in the order of the names of a desk's
// view: alone, ol shows the first, and its Tab the next (turn).
var lenses = []lens{
	{name: "read", makes: readLens, typed: true},
	{name: "diff", makes: diffLens, keys: diffKeys, scope: scope},
	{name: "hist", makes: histLens, keys: histKeys},
	{name: "info", makes: infoLens},
}
