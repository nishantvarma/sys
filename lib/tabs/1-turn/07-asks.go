// asks is what each word asks to have done. Any other word is a tab.
var asks = map[string]Do{
	"next": Go, "prev": Go, "last": Go,
	"show": Show, "only": Only, "close": Close,
	"new": New, "split": Split, "stack": Stack, "start": Start,
}
