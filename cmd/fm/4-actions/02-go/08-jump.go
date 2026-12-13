// jump goes to the folder zoxide has for the words typed.
func (m *fm) jump() {
	q := m.ask("z: ", "")
	if q == "" {
		return
	}
	out, err := exec.Command("zoxide", append([]string{"query"},
		strings.Fields(q)...)...).Output()
	if _, ended := err.(*exec.ExitError); ended {
		m.flash("no folder for " + q)
	} else if m.catch(err) {
		m.cd(strings.TrimSpace(string(out)))
	}
}
