// Ask is a prompt, which an answer comes to, or with Key the next key.
type Ask struct {
	Prompt string `json:"prompt"`
	Def    string `json:"def"`
	Key    bool   `json:"key,omitempty"`
}
