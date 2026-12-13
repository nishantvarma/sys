// stale is whether anything in the folders dirs, or one of them, is newer
// than at, within grain, as make asks: a file written, made, renamed or
// removed in a folder the watch follows stamps the file or the folder, where a
// write in the state folder stamps neither. A folder it cannot read is stale.
func stale(dirs []string, at time.Time) bool {
	for _, d := range dirs {
		fi, err := os.Stat(d)
		es, err2 := os.ReadDir(d)
		if err != nil || err2 != nil ||
			fi.ModTime().After(at.Add(-grain)) {
			return true
		}
		for _, e := range es {
			i, err := e.Info()
			if err != nil || i.ModTime().After(at.Add(-grain)) {
				return true
			}
		}
	}
	return false
}
