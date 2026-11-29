// id is a node's id on the page, as page/list makes one, so that the two
// join on it: its name, a declaration's or its text, lower case, each run
// of what is no letter nor digit a dash; a repeat gets -2, then -3.
func (s *sheet) id(n *outline.Node) string {
	name := n.Text
	if i := slices.IndexFunc(n.Runs, declared); i >= 0 {
		name = n.Runs[i].Text
	}
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !('a' <= r && r <= 'z' || '0' <= r && r <= '9')
	})
	id := strings.Join(words, "-")
	if id == "" {
		id = "part"
	}
	if s.ids[id]++; s.ids[id] > 1 {
		id += "-" + strconv.Itoa(s.ids[id])
	}
	return id
}
