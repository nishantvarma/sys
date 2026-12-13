// edited is E, as git add -p's e: the hunk the cursor is in, unstaged, as
// patch has it, put in a file of its own and opened in the panel in git's
// editor, as C's message is. Then git apply --cached --recount stages what the
// editor leaves, the hunk's head counted again, and the file goes; where git
// takes none of it, the file stays, its path said, for it holds the person's
// edit.
func edited(l *lensing, _ outline.Key) string {
	way, paths, at, err := aimed(l, false)
	switch {
	case err != nil:
		return err.Error()
	case len(way) < 3:
		return "not a hunk: s stages it whole"
	}
	top := l.made.tree.ID
	p, err := patch(top, paths[0], at, false)
	if err != nil {
		return err.Error()
	}
	f, err := os.CreateTemp("", "hunk*.diff")
	if err != nil {
		return err.Error()
	}
	_, err = f.WriteString(p)
	f.Close()
	if err == nil {
		err = panel(top, `eval "$(git var GIT_EDITOR)" '"$1"' &&`+
			` git apply --cached --recount "$1" && rm "$1" ||`+
			` { echo "the hunk as edited is kept in $1"; false; }`,
			f.Name())
	}
	if err != nil { // no one edits it
		os.Remove(f.Name())
	}
	return why(err)
}
