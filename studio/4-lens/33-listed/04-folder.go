// folder names the entries of the folder dir under n: its own note's
// parts first, read now, for they are the folder's own, then an entry each
// for the rest (entry), each paying its path (pay), but a name that starts
// with a dot, which ls leaves out; none past where the read stopped. up is
// the folders it is in, from the top, itself the last. The error is a
// folder that cannot be read.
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
		case strings.HasPrefix(e.Name(), "."):
		case p == own:
			lead = s.file(p)
		case s.pay(int64(len(p)), p):
			out = append(out, s.entry(p, up))
		}
	}
	n.Kids = append(lead, out...)
	return nil
}
