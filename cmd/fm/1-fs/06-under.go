func under(p, root string) bool {
	return root == "/" || p == root || strings.HasPrefix(p, root+"/")
}
