func (a *app) key(name, node string) {
	a.send("key", outline.Key{Name: name, Node: node})
}
