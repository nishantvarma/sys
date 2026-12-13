// Listed is a frame's tabs as List says them, a line each: where the tab
// stands (mark), its slot, or panel for the panel's, its name, the program
// running there, or - for none, then talks, if it was started to be talked to,
// and last its label, if it has one, after a #.
func Listed(slots []Slot) string {
	var lines []string
	for _, s := range slots {
		name := s.Name
		if s.Panel {
			name = "panel"
		}
		for i, t := range s.Tabs {
			line := []string{s.mark(i), name, t.Name,
				cmp.Or(t.Run, "-")}
			if t.Talks {
				line = append(line, "talks")
			}
			if t.Label != "" {
				line = append(line, "#", t.Label)
			}
			lines = append(lines, strings.Join(line, " "))
		}
	}
	return strings.Join(lines, NL)
}
