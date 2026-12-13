// part reads the row named id in a diff's or a history's tree t, as changed
// names its rows
// (`cmd/ol/5-git/2-diff/05-changed.go:/The rest are named by/`), the one place
// a row's name is read back: way is the way down to what an act takes there
// (trail), from the changeset the row is in, its top row, a section or a
// commit, to the hunk, a line's too, else the file, else the changeset; paths
// are the files that takes, each its row's name past the changeset's, from the
// top; and at is the line a hunk starts at. way is nil for a row the tree does
// not hold.
func part(t *outline.Node, id string) (way []*outline.Node, paths []string,
	at int) {
	way = trail(t.Kids, id)
	if len(way) == 0 {
		return nil, nil, 0
	}
	switch {
	case len(way) > 2 && way[2].Kind == "hunk":
		h := way[2].ID
		at, _ = strconv.Atoi(h[strings.LastIndex(h, "@")+1:])
		way = way[:3]
	case len(way) > 1:
		way = way[:2]
	}
	files := way[0].Kids
	if len(way) > 1 {
		files = way[1:2]
	}
	for _, f := range files {
		paths = append(paths, strings.TrimPrefix(f.ID, way[0].ID+"#"))
	}
	return way, paths, at
}
