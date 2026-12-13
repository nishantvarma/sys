// Write puts line in a state file, whole (Put).
func Write(p, line string) error {
	return Put(p, []byte(line+"\n"))
}
