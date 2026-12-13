// reveal puts the cursor on p's row, fm standing in its folder, or goes
// into p when it is a folder. A content search's line waits in hit for the
// next edit there.
func (m *fm) reveal(p string, line int) {
	if !filepath.IsAbs(p) {
		p = filepath.Join(m.cwd, p)
	}
	if isDir(p) {
		m.cd(p)
		return
	}
	if m.seek(p); m.cur() == p {
		m.hit, m.line = p, line
	}
}
