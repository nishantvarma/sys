// rank orders a folder's children: numbered ones first, folder or not;
// then folders and links; then files.
func rank(f entry) int {
	switch {
	case number(f.name) != "":
		return 0
	case f.dir || f.link:
		return 1
	}
	return 2
}
