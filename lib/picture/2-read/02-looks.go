// looks are the lines that say how a chart looks and not what it says: colours
// and comments.
var looks = regexp.MustCompile(`^(?:%%|classDef |class |style |linkStyle )`)
