// key sends the program a key, which it acts on till it draws or asks.
func (a *app) key(k tree.Key) {
	a.acting, a.one = true, false
	a.out.Encode(tree.Msg{Key: &k})
}
