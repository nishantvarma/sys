// go skips the root, as it does any file whose name starts with _.
// -o names another file to write, as `sh/check:/-- tangled/` asks
roots, err := filepath.Glob("_*.go")
check(err)
if len(roots) != 1 {
	check(fmt.Errorf("want one root, _name.go: found %q", roots))
}
root, err := os.ReadFile(roots[0])
check(err)
file := roots[0][1:]
if len(os.Args) > 1 {
	if len(os.Args) != 3 || os.Args[1] != "-o" {
		check(fmt.Errorf("usage: tangle [-o file]"))
	}
	file = os.Args[2]
}
