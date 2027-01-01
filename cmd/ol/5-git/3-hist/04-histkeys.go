// histKeys are hist's own keys (`doc/usage.md:/### Hist/`): its steps, then R.
var histKeys = slices.Concat(steps, []binding{
	{"R", "reload", "read git again", reload},
})
