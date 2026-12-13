// lenses are the ways to see a thing, in the order of the lens view's tabs:
// alone, ol shows the first, and its Tab the next (run).
var lenses = []lens{
	{name: "render", makes: rendered, typed: true},
	{name: "diff", makes: diffed, keys: diffKeys, scope: scope},
	{name: "log", makes: logged, keys: logKeys},
	{name: "object", makes: objected},
}
