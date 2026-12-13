// verbsOf are the verbs c has for the thing at at, none where it knows no kind
// of it.
func verbsOf(at string) ([]verb, error) {
	out, err := exec.Command("c", "-v", at).Output()
	var vs []verb
	for _, row := range strings.Split(string(out), NL) {
		if f := strings.Fields(row); len(f) == 5 {
			vs = append(vs, verb{f[0], f[1], f[2] == "*", f[3],
				f[4]})
		}
	}
	return vs, err
}
