// looks is each kind's look: marks as ls -F gives them, a diff coloured as git
// colours it.
var looks = map[string]look{
	"bad":     {Color: palette.Minus, Mark: "@", Said: palette.Gone},
	"link":    {Color: palette.Link, Mark: "@"},
	"dir":     {Color: palette.Accent, Mark: "/"},
	"exec":    {Color: palette.Plus, Mark: "*"},
	"add":     {Color: palette.Plus},
	"del":     {Color: palette.Minus},
	"hunk":    {Color: palette.Link},
	"meta":    {Color: palette.Faint},
	"waits":   {Color: palette.Faint},
	"section": {Color: palette.Accent},
}
