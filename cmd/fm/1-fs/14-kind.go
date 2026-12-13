func kind(f entry) string {
	switch {
	case f.bad:
		return "bad"
	case f.link:
		return "link"
	case f.dir:
		return "folder"
	case f.exec:
		return "exec"
	default:
		return "file"
	}
}
