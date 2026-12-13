// fit is s cut to w columns, a control rune in it as ?.
func fit(s string, w int) string {
	var b strings.Builder
	for _, r := range s {
		t, n := tty.Shown(r, 0)
		if w -= n; w < 0 {
			break
		}
		b.WriteString(t)
	}
	return b.String()
}
