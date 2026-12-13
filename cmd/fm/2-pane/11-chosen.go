// chosen is the rows chosen, sorted, for a map's order is random.
func (m *fm) chosen() []string {
	var out []string
	for p := range m.sel {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}
