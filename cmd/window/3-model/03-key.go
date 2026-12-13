// key sends the program a key, which it acts on till it draws or asks.
func (a *app) key(k outline.Key) {
	a.acting, a.one = true, false
	a.out.Encode(outline.Msg{Key: &k})
}
