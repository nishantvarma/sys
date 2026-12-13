// ref matches a chunk's ref and a backslash before it, which makes it text.
var ref = regexp.MustCompile(`(\\?)<<([^<>]+)>>`)
