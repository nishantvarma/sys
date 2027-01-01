// Msg is one line on the wire, a JSON object with one part set: Draw, Ask
// and Copy go to the view; Key, Answer and Size come back.
type Msg struct {
	Draw   *Draw   `json:"draw,omitempty"`
	Ask    *Ask    `json:"ask,omitempty"`
	Copy   *Clip   `json:"copy,omitempty"`
	Key    *Key    `json:"key,omitempty"`
	Answer *Answer `json:"answer,omitempty"`
	Size   *Size   `json:"size,omitempty"`
}
