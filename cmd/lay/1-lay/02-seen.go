// seen is a line for each group that shows, its place and its tag, and under
// it one for each tab, where it shows more than one, or a group in it.
func seen(d *desk.Desk, s *desk.Spot, in string) (out string) {
	for _, k := range s.Kids {
		switch {
		case !k.Shows():
		case k.Kids != nil:
			out += in + k.At.String() + "  " +
				row(d.Tag(k, k.Line.Name)) + NL +
				seen(d, k, in+"  ")
		case len(s.Shown()) > 1:
			out += in + k.At.String() + " " + k.Line.Name + NL
		}
	}
	return out
}
