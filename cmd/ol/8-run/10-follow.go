// follow goes where cur is said, where ol was given no thing, and from there
// on its rows are the new thing's. With nothing said yet it is on the folder
// it runs in.
func (l *lensing) follow() {
	c := state.Read(l.curf)
	if l.follows && c != "" && c != l.said {
		l.said, l.at, l.row = c, c, ""
	}
	if l.at == "" {
		l.at, _ = os.Getwd()
	}
}
