func declares(n *outline.Node) bool {
	return slices.ContainsFunc(n.Runs,
		func(r *outline.Node) bool { return r.Kind == "name" })
}
