// reveal puts the cursor on p, a file's row, fm in its directory (seek),
// and goes into p when it is a directory. A content
// search brings a line with it, which waits on hit for the next edit
// there.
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
