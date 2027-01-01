// Outside is the environment of a program on the window's desk, none, from
// whatever desk, tmux or terminal this one runs in.
func Outside() []string {
	env := slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "TMUX") ||
			strings.HasPrefix(v, "FR") ||
			strings.HasPrefix(v, "WINDOWID")
	})
	return append(env, "FR_WINDOW=none")
}
