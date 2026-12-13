// Reply is what the window answers an ask, a line of JSON on the same
// connection: what it says, or why it does not.
type Reply struct {
	Said string `json:"said,omitempty"`
	Err  string `json:"err,omitempty"`
}
