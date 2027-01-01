// Unsaved are the files that eds hold unsaved in a window, each by its path
// (Text).
func Unsaved(win string) (files []string) {
	texts, _ := os.ReadDir(Text(win, ""))
	for _, t := range texts {
		files = append(files, strings.ReplaceAll(t.Name(), `\`, "/"))
	}
	return files
}
