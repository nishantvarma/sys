// Tree is the folder of sys, the one above the bin/ that this program is in.
// Its cmd/fr has the names that all desks share.
var Tree = func() string {
	p, err := os.Executable()
	if err == nil {
		p, err = filepath.EvalSymlinks(p)
	}
	if err != nil {
		return "."
	}
	return filepath.Dir(filepath.Dir(p))
}()
