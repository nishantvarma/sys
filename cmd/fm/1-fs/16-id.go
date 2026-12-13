// id is a row's id: its folder and its name, joined but not cleaned, so
// that . and .. stay rows rather than the folders they name.
func id(dir, name string) string {
	return strings.TrimSuffix(dir, "/") + "/" + name
}
