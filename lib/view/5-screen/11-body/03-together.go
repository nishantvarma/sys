func together(a, b string) bool {
	list := func(k string) bool { return k == "item" || k == "step" }
	return a == b || list(a) && list(b) || written(a) && written(b)
}
