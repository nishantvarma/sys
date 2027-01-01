// Free is a name that no other in a group has, nor the group, nor the shape of
// it: this one, or the first of name.2 and on, and for none the first number.
func (s *Spot) Free(name string) string {
	as := cmp.Or(name, "1")
	for i := 2; s.kid(as) != nil || s.Line.Name == as ||
		s.Line.shaped().Shape == as; i++ {
		if as = strconv.Itoa(i); name != "" {
			as = name + "." + as
		}
	}
	return as
}
