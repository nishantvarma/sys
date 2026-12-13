// framed runs verb only where a frame can be: in gio's window, or on the
// tmux server $TMUX names. With $TMUX unset tmux finds a server of its
// own, and the verb would act on a frame, or a pane, the caller is not in;
// so it says so and does nothing.
func framed(verb func(args []string) error) func(args []string) error {
	return func(args []string) error {
		if !windowed() && os.Getenv("TMUX") == "" {
			return errors.New("not in a frame")
		}
		return verb(args)
	}
}
