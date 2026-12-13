// changed are the rows of folder now that a program just wrote: new since
// was, the same folder drawn before, or of another size, and of this minute.
// So a row that a filter hid, or whose age alone is another, is none.
func changed(was, now *outline.Node) map[string]bool {
	if was == nil || was == now || now.Kind != "folder" ||
		was.ID != now.ID {
		return nil
	}
	facts := func(n *outline.Node) (size, age string) {
		f := strings.Fields(strings.Join(n.Tags, " "))
		if len(f) != 2 { // a folder, or a link
			return "", ""
		}
		return f[0], f[1]
	}
	before := map[string]string{}
	for _, n := range was.Kids {
		before[n.ID], _ = facts(n)
	}
	ids := map[string]bool{}
	for _, n := range now.Kids {
		size, age := facts(n)
		if age == "now" && size != before[n.ID] {
			ids[n.ID] = true
		}
	}
	return ids
}
