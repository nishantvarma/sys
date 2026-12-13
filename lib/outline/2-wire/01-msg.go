// msg is one line on the wire, a JSON object with one part set: draw, ask
// and copy go to the view; key, answer and size come back.
type msg struct {
	Draw   *draw   `json:"draw,omitempty"`
	Ask    *ask    `json:"ask,omitempty"`
	Copy   *clip   `json:"copy,omitempty"`
	Key    *Key    `json:"key,omitempty"`
	Answer *answer `json:"answer,omitempty"`
	Size   *size   `json:"size,omitempty"`
}
