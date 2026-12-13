// there is whether p is taken by anything, a link to nowhere too.
func there(p string) bool { _, err := os.Lstat(p); return err == nil }
