// entry is one entry of a folder, named by its path, so that a key on it
// says it, and saying its name with its NN- off (unnumbered): a folder, of
// kind dir, or a file; and what it holds waits its turn (read): a
// folder's entries, but one it is in already, which a link leads back
// round to, and a file's parts, when a reader knows its kind by its name
// and is no program, too slow to run for every file of a folder. A link to
// nothing is its name alone.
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
		n.Kind = "dir"
		round := slices.ContainsFunc(up, func(u os.FileInfo) bool {
			return os.SameFile(u, fi)
		})
		if !round { // a copy of up, for its fellows wait with theirs
			up := append(slices.Clip(up), fi)
			s.next = append(s.next, unread{n, up})
		}
	}
	return n
}
