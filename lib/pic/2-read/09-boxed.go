// boxed is the box a line starts with, by its name, with its words when they
// are said there, and the rest of the line; nil when it starts with none.
func (c *chart) boxed(l string, names map[string]*box) (*box, string) {
	name := named.FindString(l)
	if name == "" {
		return nil, l
	}
	l = l[len(name):]
	b := names[name]
	if b == nil {
		b = &box{text: []string{name}}
		names[name], c.boxes = b, append(c.boxes, b)
	}
	for _, s := range shapes {
		if open, ok := strings.CutPrefix(l, s[0]); ok {
			said, rest, shut := strings.Cut(open, s[1])
			if !shut {
				return nil, l
			}
			b.text, l = broken.Split(strings.Trim(said, ` "`), -1),
				rest
			break
		}
	}
	return b, strings.TrimLeft(l, " ")
}
