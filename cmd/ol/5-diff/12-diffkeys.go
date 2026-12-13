// diffKeys are the diff's own keys (`cmd/ol/cheatsheet:/the keys/`): the
// steps, which run in the panel, then the rest in fm's order.
var diffKeys = slices.Concat(steps, []binding{
	{"d", "discard the hunk, the file or the section, on d again",
		discarded},
	{"E", "edit the hunk, then stage it, in the panel", edited},
	{"R", "read git again", reload},
	{"s", "stage the hunk, the file or the section", staging(true)},
	{"u", "unstage the hunk, the file or the section", staging(false)},
})
