func (a *app) send(kind string, v any) {
	if kind == "key" {
		a.acting, a.one = true, false
	}
	a.out.Encode(object{kind: v})
}
