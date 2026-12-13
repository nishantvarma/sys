// tally is what a hidden part holds, said at its row's right (facts): a code's
// or a table's lines, a list's steps done, or its row count, named by kind
// when alike.
func tally(n *outline.Node) string {
	switch n.Kind {
	case "code":
		return count(strings.Count(n.Text, "\n")+1, "line")
	case "table":
		return count(len(n.Kids), "line")
	}
	rows := branches(n)
	if len(rows) == 0 {
		return ""
	}
	kindOf := func(r *outline.Node) string {
		if written(r.Kind) {
			return "line"
		}
		return r.Kind
	}
	kind, done := kindOf(rows[0]), 0
	for _, r := range rows {
		if kindOf(r) != kind {
			kind = "part"
		}
		if slices.Contains(r.Tags, "done") {
			done++
		}
	}
	if kind == "step" {
		return fmt.Sprintf("%d of %d done", done, len(rows))
	}
	return count(len(rows), kind)
}
