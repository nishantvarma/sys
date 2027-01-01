// watch wakes the lens as what it shows changes: cur, where it goes with that;
// what eds hold unsaved, where it may show a typed lens (held); and what its
// tree was made of, which draw has it follow.
func (l *lensing) watch() (err error) {
	var dirs []string
	if l.follows {
		dirs = append(dirs, filepath.Dir(l.curf))
	}
	if !l.fixed || lenses[l.lens].typed {
		dirs = append(dirs, state.Text(l.win, ""))
	}
	l.watcher, err = watch.New(l.ui.Wake, dirs...)
	return err
}
