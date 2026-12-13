// rgb is a colour, #rrggbb, as SGR says one: r;g;b.
func rgb(c string) string {
	n, _ := strconv.ParseUint(strings.TrimPrefix(c, "#"), 16, 32)
	return fmt.Sprintf("%d;%d;%d", n>>16, n>>8&0xff, n&0xff)
}
