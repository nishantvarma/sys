// historyKeys are the history's own keys (`doc/usage.md:/### History/`): its
// steps, then R.
var historyKeys = slices.Concat(steps, []binding{
	{"R", "reload", "read git again", reload},
})
