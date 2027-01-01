// check ends fr on an error, and says what is wrong as fr's, or by the letter
// of the verb that asked, or how fr is used as it is.
func check(err error) {
	if err == nil {
		return
	}
	why := err.Error()
	if !strings.HasPrefix(why, "usage: ") {
		why = cmp.Or(os.Getenv("letter"), "fr") + ": " + why
	}
	fmt.Fprintln(os.Stderr, why)
	os.Exit(1)
}
