// entry is one entry of a folder, named by its path, so that a key on it
// says it, and saying its name with its NN- off (unnumbered): a folder, of
// kind dir, its parts under it in turn, but one it is in already, which a
// link leads back round to; else a file, its parts under it (file). Its
// name heads it, so what its reader reads as its title is a part like the
// rest: a paragraph, which an outline says beside the entry, or a section
// when parts are under it.
func (s *listing) entry(p string, up []os.FileInfo) *outline.Node {
	n := &outline.Node{ID: p, Kind: "file",
		Text: unnumbered(filepath.Base(p))}
	fi, err := os.Stat(p)
	switch {
	case err != nil: // a link to nothing: its name alone
	case !fi.IsDir():
		n.Kids = s.file(p)
	default:
		n.Kind = "dir"
		round := slices.ContainsFunc(up, func(u os.FileInfo) bool {
			return os.SameFile(u, fi)
		})
		if !round {
			n.Kids, _ = s.folder(p, append(up, fi))
		}
	}
	if len(n.Kids) > 0 && n.Kids[0].Kind == "title" {
		n.Kids[0].Kind = "para"
		if len(n.Kids[0].Kids) > 0 {
			n.Kids[0].Kind = "section"
		}
	}
	return n
}
