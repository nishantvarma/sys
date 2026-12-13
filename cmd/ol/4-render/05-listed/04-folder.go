// folder puts the entries of dir under n: its own note's parts first, then an
// entry for each of the rest (entry), each paying for its path (pay). It skips
// names that start with a dot, as ls does, and what git ignores, as git status
// does, and stops where the read stopped. up is the folders dir is in, from
// the top, itself last.
func (s *listing) folder(n *outline.Node, dir string,
	up []os.FileInfo) error {
	es, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	own, _, _ := outline.Note(dir)
	var lead, out []*outline.Node
	for _, e := range es {
		if s.why != nil {
			break
		}
		p := filepath.Join(dir, e.Name())
		switch {
		case strings.HasPrefix(e.Name(), "."), s.ignored[p]:
		case p == own:
			lead = s.file(p)
		case s.pay(int64(len(p)), p):
			out = append(out, s.entry(p, up))
		}
	}
	n.Kids = append(lead, out...)
	return nil
}
