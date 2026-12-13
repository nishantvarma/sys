// entry is a node for the entry at p, its id the path and its text the name
// with its NN- off (unnumbered). What it holds waits its turn (read): a
// folder's entries, unless a link leads back round to a folder it is in, and a
// file's parts, unless its reader is a program, too slow to run for every
// file. A link to nothing is its name alone.
func (s *listing) entry(p string, up []os.FileInfo) *outline.Node {
	n := &outline.Node{ID: p, Kind: "file",
		Text: unnumbered(filepath.Base(p))}
	fi, err := os.Stat(p)
	switch {
	case err != nil:
	case !fi.IsDir():
		if r, known := readerOf(thing{note: p}); known && !r.program {
			s.next = append(s.next, unread{n, nil})
		}
	default:
		n.Kind = "folder"
		round := slices.ContainsFunc(up, func(u os.FileInfo) bool {
			return os.SameFile(u, fi)
		})
		if !round { // a copy of up, which its fellows share
			up := append(slices.Clip(up), fi)
			s.next = append(s.next, unread{n, up})
		}
	}
	return n
}
