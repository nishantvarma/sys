// within is what a hunk's head says it is in: the declaration git names after
// its @@, cut before its parameters, so that func diffed(th thing) reads func
// diffed; or, with none, the line it starts at, at.
func within(l string, at int) string {
	_, d, _ := strings.Cut(l[2:], "@@")
	d = strings.TrimSpace(d)
	if i := regexp.MustCompile(`\w\(`).FindStringIndex(d); i != nil {
		d = d[:i[0]+1]
	}
	if d = strings.TrimRight(d, " {"); d != "" {
		return d
	}
	return "line " + strconv.Itoa(max(at, 1))
}
