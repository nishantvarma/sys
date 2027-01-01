// says is a word of fr for a desk, with the words it takes, least of them or
// more, and prints what it says. Where $FR_WINDOW is none the desk is that of
// sys's window (said): the window sets it for what it starts, and any program
// may, in a tmux pane too, to reach the window. Any other is tmux's (done).
func says(least int, usage string) func(args []string) error {
	word, _, _ := strings.Cut(usage, " ")
	words = append(words, word)
	return func(args []string) error {
		do := done
		if os.Getenv("FR_WINDOW") == "none" {
			do = said
		}
		if len(args) < least {
			return errors.New("usage: fr " + usage)
		}
		if n := len(args); word == "move" { // as desk.Do has the two
			args = append(args[:n-2], args[n-2]+"  "+args[n-1])
		}
		out, err := do(word, args)
		if out != "" {
			fmt.Println(out)
		}
		return err
	}
}
