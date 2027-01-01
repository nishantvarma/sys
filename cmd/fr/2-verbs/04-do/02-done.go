// done does a word of fr on a desk in tmux, and returns what it says. What is
// wrong with one that a key or a press said goes to the message line
// (answered). Where there is no desk a hand still means the pane beside.
func done(word string, args []string) (said string, err error) {
	a := asked{word: word, args: args, pane: os.Getenv("TMUX_PANE")}
	if len(args) > 1 && args[0] == "-t" {
		a.pane, a.args, a.named = args[1], args[2:], true
	}
	a.dir, _ = os.Getwd()
	switch id := a.desk(); {
	case id != "":
		err = turn(id, func(h *host) (err error) {
			said, err = h.word(a)
			return err
		})
	case word == "hand" && os.Getenv("TMUX") != "":
		err = beside(a.pane, strings.Join(a.args, " "))
	default:
		err = noDesk
	}
	if a.named {
		err = answered(a.pane, err)
	}
	return said, err
}
