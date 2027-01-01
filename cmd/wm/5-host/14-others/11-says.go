// says is what a window is, a row for each thing that it says, or "" of none.
func (o *other) says() (rows string) {
	if o == nil {
		return ""
	}
	for _, row := range [][2]string{{"title", o.By.Title},
		{"class", o.By.Class}, {"window", fmt.Sprintf("%#x", o.Slot)},
		{"process", strconv.Itoa(o.By.Process)}} {
		if row[1] != "" && row[1] != "0" {
			rows += fmt.Sprintf("%-9s%s\n", row[0], row[1])
		}
	}
	return strings.TrimSuffix(rows, NL)
}
