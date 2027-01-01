// Fr is a run of fr on words, from the name that the program runs as (Name).
func Fr(name string, words ...string) *exec.Cmd {
	c := exec.Command("fr", words...)
	c.Env = append(os.Environ(), "FR="+name)
	return c
}
