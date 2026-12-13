// At is the address of a note's line, path:line, which is the id Text
// gives the item there.
func At(path string, line int) string {
	return path + ":" + strconv.Itoa(line)
}
