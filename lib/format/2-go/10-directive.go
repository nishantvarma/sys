// directive matches a comment that is one, as go/ast tells one.
var directive = regexp.MustCompile(`^//[a-z0-9]+:[a-z0-9]`)
