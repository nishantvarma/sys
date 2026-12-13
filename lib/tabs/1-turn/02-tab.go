// Tab is a slot's tab: its name, the label a person gave it, or "", the
// program running there, if the host finds one, whether it was started to be
// talked to, whether it is in sight, and whether the eye is on it.
type Tab struct {
	Name, Label, Run  string
	Talks, Sight, Eye bool
}
