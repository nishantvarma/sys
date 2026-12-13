// crumbs is a path in the parts the head says: from home when under it, ~ for
// home itself, else from the root.
func (v *Term) crumbs(p string) []string {
	h := v.home
	switch {
	case h != "" && p == h:
		return []string{"~"}
	case h != "" && strings.HasPrefix(p, h+"/"):
		return strings.Split(p[len(h)+1:], "/")
	case p == "/":
		return []string{"/"}
	}
	parts := strings.Split(strings.TrimPrefix(p, "/"), "/")
	if strings.HasPrefix(p, "/") {
		parts[0] = "/" + parts[0]
	}
	return parts
}
