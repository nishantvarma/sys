// environ is env without COLUMNS, LINES, TERMCAP and TERM, with st's TERM
// first.
func environ(env []string) []string {
	out := []string{"TERM=" + termname}
	for _, kv := range env {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "COLUMNS", "LINES", "TERMCAP", "TERM":
		default:
			out = append(out, kv)
		}
	}
	return out
}
