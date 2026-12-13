// newest is whether way, as part reads it, ends in the newest commit unpushed,
// the one u undoes.
func newest(way []*outline.Node) bool {
	return len(way) == 2 && way[0].ID == "unpushed" &&
		way[1] == way[0].Kids[0]
}
