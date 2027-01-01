func declares(n *tree.Node) bool {
	return slices.ContainsFunc(n.Runs,
		func(r *tree.Node) bool { return r.Kind == "name" })
}
