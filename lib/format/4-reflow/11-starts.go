// starts is whether a line that begins with the words ws reads as a mark,
// which no line refilled may: a bullet, a box, a head of #s, a fence.
func starts(ws []string) bool {
	line := strings.Join(ws[:min(2, len(ws))], " ")
	return outline.Mark(line) > 0 || head(line) > 0 || fence(line) != ""
}
