// Head is a note's head: its first item's text, the title, and the items
// under that as one paragraph, the lead.
func Head(items []*Node) (title, lead string) {
	if len(items) == 0 {
		return "", ""
	}
	return items[0].Text, said(items[0].Kids)
}
