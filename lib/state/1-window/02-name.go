// Name is the name of the desk that a program runs as, "view/read", as $FR
// says it, empty off a desk. It is taken out of the environment, so that what
// the program starts has no name.
func Name() string {
	s := os.Getenv("FR")
	os.Unsetenv("FR")
	return s
}
