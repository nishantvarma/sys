func bindings(kind string) []binding {
	if kind == "outline" {
		return slices.Concat(reads, folds)
	}
	return reads
}
