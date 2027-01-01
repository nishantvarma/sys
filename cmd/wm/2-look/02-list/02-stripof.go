func stripOf(rs []view.Run) *strip {
	k := &strip{}
	for _, r := range rs {
		k.put(run{text: r.Text, fg: r.Color, bg: r.Ground,
			bold: r.Bold, underline: r.Under})
	}
	return k
}
