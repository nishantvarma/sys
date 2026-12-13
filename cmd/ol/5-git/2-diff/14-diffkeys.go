// diffKeys are the diff's own keys (`doc/usage.md:/### Diff/`): the
// steps, which run in the panel, then the rest in fm's order.
var diffKeys = slices.Concat(steps, []binding{
	{"E", "change", "edit the hunk, then stage it, in the panel", edited},
	{"R", "reload", "read git again", reload},
	{"s", "stage", "stage the hunk, the file or the section",
		staging(true)},
	{"u", "unstage", "unstage the hunk, the file or the section;" +
		" undo the newest commit, if not pushed",
		staging(false)},
	{"X", "remove", "discard the hunk, the file or the section",
		discarded},
})
