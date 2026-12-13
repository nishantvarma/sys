func (a *app) send(kind string, v any) {
	a.acting = a.acting || kind == "key"
	a.out.Encode(object{kind: v})
}
