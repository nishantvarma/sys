// said asks the window for a word, and returns what it says. One that only
// changes the text needs none, and is done on that where no window shows it.
func said(word string, args []string) (string, error) {
	name := strings.Join(args, " ")
	switch {
	case word == "add":
		args = []string{desk.Quoted(args...)}
	case word == "type" && args[0] == "-y":
		word, args = "force", args[1:]
	}
	out, err := ask(word, args)
	if err == noWindow && name != "-" && slices.Contains(
		[]string{"away", "close", "full", "loose", "move",
			"show"}, word) {
		from := desk.From(os.Getenv("FR"), os.Getenv("card"))
		err = desk.Edit("none", func(d *desk.Desk) error {
			at, err := d.Do(word, name, from)
			if err == nil {
				out = d.Moved(word, at)
			}
			return err
		})
	}
	return out, err
}
