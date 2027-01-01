// toldVerb is what a pane tells fr of itself (start), on the desk that is
// $FR_WINDOW. One that went with its line is no error; and any other goes to
// the message line, for nobody reads it here (answered).
func toldVerb(do func(*host, *pane) error) func(args []string) error {
	return func(args []string) error {
		if len(args) != 1 {
			return errors.New("usage: fr ended PANE | said PANE")
		}
		return answered(args[0], turn(os.Getenv("FR_WINDOW"),
			func(h *host) error {
				if p := h.by(args[0]); p != nil {
					return do(h, p)
				}
				return nil
			}))
	}
}
