// lenses are the ways to see a thing, in the order of the lens view's tabs:
// alone, ol shows the first, and its Tab the next (turn).
var lenses = []lens{
	{name: "render", makes: rendered, typed: true},
	{name: "diff", makes: diffed, keys: diffKeys, scope: scope},
	{name: "history", makes: historied, keys: historyKeys},
	{name: "inspect", makes: inspected},
}
