// The roles, and the terminal's 16, are the chosen palette's. They are set
// once as the package starts, before a package that keeps a copy, as the
// window's ansi does, reads them.
var (
	Panel     = chosen.Panel
	Fore      = chosen.Fore
	Soft      = chosen.Soft
	Rule      = chosen.Rule
	Accent    = chosen.Accent
	Plus      = chosen.Plus
	Minus     = chosen.Minus
	Quiet     = chosen.Quiet
	Faint     = chosen.Faint
	Link      = chosen.Link
	Bar       = chosen.Bar
	Gone      = chosen.Gone
	Back      = chosen.Back
	Selection = chosen.Selection
	Focus     = chosen.Focus
	ANSI      = chosen.ANSI
)
