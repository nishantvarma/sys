// links are the links out of a rank's boxes, from the first.
func links(r []*box) (ls []*link) {
	for _, b := range r {
		ls = append(ls, b.out...)
	}
	return ls
}
