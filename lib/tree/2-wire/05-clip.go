// Clip is text for sel, X's clipboard or its primary selection (tty.Primary).
type Clip struct {
	Sel  string `json:"sel"`
	Text string `json:"text"`
}
