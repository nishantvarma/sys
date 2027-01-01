// readShape reads a shape: rows of parts, each of parts side by side. A + is
// of a _, which may have a least or a size.
func readShape(text string) (*Part, error) {
	for _, op := range "/|" {
		pieces := cut(text, op)
		if len(pieces) == 1 {
			continue
		}
		p := &Part{Op: string(op), Pull: 1, Least: 1}
		for _, s := range pieces {
			k, err := readShape(s)
			if err != nil {
				return nil, err
			}
			p.Kids = append(p.Kids, k)
		}
		return p, nil
	}
	text = strings.TrimSpace(text)
	m := unit.FindStringSubmatch(text)
	if m == nil || m[6] != "" && (m[2] != "_" || m[4] == "*") {
		return nil, fmt.Errorf("%q is no place", text)
	}
	p := &Part{Word: m[2], Mark: m[3] + m[6], Pull: 1, Least: 1}
	if p.Word == "" {
		k, err := readShape(m[1])
		if err != nil {
			return nil, err
		}
		p.Op, p.Kids = "|", []*Part{k}
	}
	switch n, _ := strconv.Atoi(m[5]); m[4] {
	case ":":
		p.Pull, p.Least = 0, n
	case ">":
		p.Least = n
	case "*":
		p.Pull = n
	}
	return p, nil
}
