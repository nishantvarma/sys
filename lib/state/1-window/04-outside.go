// Outside is the environment of a program in the window's frame, none, from
// whatever frame or tmux this one runs in.
func Outside() []string {
	env := slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "TMUX") ||
			strings.HasPrefix(v, "FR")
	})
	return append(env, "FR_WINDOW=none")
}
