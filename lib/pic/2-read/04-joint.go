// joint is what joins two boxes: --> or ---, with a word as -->|word| or as
// -- word -->.
var joint = regexp.MustCompile(`^(?:-- +([^->|]+?) +--(>|-)|` +
	`--+(>|-)(?:\|([^|]*)\|)?) *`)
