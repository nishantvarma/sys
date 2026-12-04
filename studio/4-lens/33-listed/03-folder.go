// folder is the parts of the folder dir: its own note's first, then an
// entry each for the rest (entry), but a name that starts with a dot,
// which ls leaves out; none past where the read stopped. up is the
// folders it is in, from the top, itself the last, so that a link back to
// one is not followed round. The error is a folder that cannot be read.
func (s *listing) folder(dir string, up []os.FileInfo) (
	[]*outline.Node, error) {
	es, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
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
		default:
			out = append(out, s.entry(p, up))
		}
	}
	return append(lead, out...), nil
}
