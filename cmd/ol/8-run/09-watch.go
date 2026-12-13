// watch wakes the lens as what it shows changes: cur, where it goes with that;
// what ed holds unsaved, where it may show a typed lens (noted); and what its
// tree was made of, which draw has it follow.
func (l *lensing) watch() (err error) {
	var dirs []string
	if l.follows {
		dirs = append(dirs, filepath.Dir(l.curf))
	}
	if !l.fixed || lenses[l.lens].typed {
		dirs = append(dirs, filepath.Dir(l.unsavedf),
			filepath.Dir(l.textf))
	}
	l.watcher, err = watch.New(l.ui.Wake, dirs...)
	return err
}
