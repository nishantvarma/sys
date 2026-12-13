// link is @: it puts here a link to each row held, by the way there from here
// (way), and what is linked is held no more.
func (m *fm) link() {
	m.clip = slices.DeleteFunc(m.clip, func(src string) bool {
		return m.put(src, "ln", "-sT", "--", m.way(src))
	})
}
