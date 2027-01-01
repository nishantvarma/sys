// check ends lay on an error, before it has said anything.
func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "lay:", err)
		os.Exit(1)
	}
}
