// logKeys are the log's own keys (`cmd/ol/cheatsheet:/the keys/`): its steps,
// then R.
var logKeys = slices.Concat(steps, []binding{
	{"R", "read git again", reload},
})
