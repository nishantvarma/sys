func bindings(kind string) []binding {
	switch kind {
	case "picture":
		return scrolls
	case "outline":
		return slices.Concat(reads, folds)
	}
	return reads
}
