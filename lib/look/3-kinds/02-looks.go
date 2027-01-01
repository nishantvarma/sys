// looks is each kind's look: marks as ls -F gives them, a diff coloured as git
// colours it.
var looks = map[string]look{
	"bad":     {Color: Minus, Mark: "@", Said: Gone},
	"link":    {Color: Link, Mark: "@"},
	"folder":  {Color: Accent, Mark: "/"},
	"exec":    {Color: Plus, Mark: "*"},
	"add":     {Color: Plus},
	"del":     {Color: Minus},
	"hunk":    {Color: Link},
	"meta":    {Color: Faint},
	"waits":   {Color: Faint},
	"section": {Color: Accent},
}
