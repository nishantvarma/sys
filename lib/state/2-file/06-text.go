// Text is where a window keeps the text of a file that ed holds unsaved, which
// is the mark that ed does: it is there from an edit till a save, or till ed
// ends. It is called by the file's path, with \ for each /. Where a file named
// the one that was held, and another had its text, they are made this.
func Text(win, file string) string {
	in := Path("unsaved", win)
	if was := Read(in); was != "" {
		os.Remove(in)
		os.Mkdir(in, 0o755)
		os.Rename(Path("text", win), Text(win, was))
	}
	return filepath.Join(in, strings.ReplaceAll(file, "/", `\`))
}
