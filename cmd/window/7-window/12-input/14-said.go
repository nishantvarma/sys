// said opens in ed all that the panel's terminal has said, by e, as e %2 does
// (`sh/e:/is a text too/`).
func (v *window) said() {
	c := exec.Command("e", v.s.panes[v.s.panel].tab)
	c.Dir, c.Env = v.s.dir, v.s.env
	outline.Start(c)
}
