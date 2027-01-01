// openVerb opens a desk of tmux's on the folder you are in, with the text of a
// file, or what every desk begins as, and says its window, @5. Bare and
// outside tmux it is fr -w, for a desk in tmux would open where nobody looks.
func openVerb(args []string) error {
	if _, err := os.Stat(append(args, ".")[0]); err != nil {
		return fmt.Errorf("no word %s, but %s", args[0],
			strings.Join(words, " "))
	}
	in := os.Getenv("TMUX") != ""
	switch {
	case len(args) > 1:
		return errors.New("usage: fr [FILE]")
	case !in && len(args) == 0:
		return windowVerb(nil)
	case !in:
		return noDesk
	}
	d, err := desk.File(append(args, "")[0])
	if err != nil {
		return err
	}
	if len(d.List()) == 0 {
		return errors.New("a desk of no group")
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	id, err := open(d, dir)
	if err == nil {
		fmt.Println(id)
	}
	return err
}
