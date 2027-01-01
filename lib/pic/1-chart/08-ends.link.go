// ends are the columns the link leaves and arrives at.
func (l *link) ends() (from, to int) {
	return l.up.at[1] + l.leave, l.low.at[1] + l.arrive
}
