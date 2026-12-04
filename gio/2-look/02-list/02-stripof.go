// stripOf is a line of sys/view's runs as the window draws it, an
// underlined one a run of its own, as a terminal's (row)
func stripOf(rs []view.Run) *strip {
	k := &strip{}
	for _, r := range rs {
		k.put(run{text: r.Text, fg: r.Color, bg: r.Ground,
			bold: r.Bold, underline: r.Under})
	}
	return k
}
