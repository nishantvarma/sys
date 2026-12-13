// ask is a prompt, which an answer comes to, or with Key the next key.
type ask struct {
	Prompt string `json:"prompt"`
	Def    string `json:"def"`
	Key    bool   `json:"key,omitempty"`
}
