// line is a screen line. Its spots say which node each column shows, for At;
// set marks set text, whose words a click names (word).
type line struct {
	ink   *ink
	spots []spot
	set   bool
}
