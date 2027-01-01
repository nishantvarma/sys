// readNames reads a text of names. What is wrong is said with its line, after
// what the text is called, of.
func readNames(text, of string) (*Names, error) {
	d := &Names{Line: Line{said: of + "line 1", raw: text}}
	up := []*Line{&d.Line} // the names that the next line may stand under
	for i, raw := range strings.Split(text, NL) {
		l := readLine(raw)
		l.said = of + "line " + strconv.Itoa(i+1)
		d.all = append(d.all, l)
		shown := strings.TrimRight(raw, " "+TAB)
		if s := strings.TrimSpace(shown); s == "" || s[0] == '#' {
			continue
		}
		if l.Name == "" && (l.Shape == "" || l.Text != "") {
			return nil, fmt.Errorf("%s: %q is no name", l.said,
				shown)
		}
		for len(up) > 1 && len(up[len(up)-1].in) >= len(l.in) {
			up = up[:len(up)-1]
		}
		in := up[len(up)-1]
		if named(in.Kids, l.Name) != nil {
			return nil, fmt.Errorf("%s: a second %s", l.said,
				cmp.Or(l.Name, "= "+l.Shape))
		}
		in.Kids = append(in.Kids, l)
		if l.Name != "" {
			up = append(up, l)
		}
	}
	return d, nil
}
