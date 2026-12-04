// grain is how coarse a file system's clock may be: it stamps a write up
// to this much before it happened.
const grain = 2 * time.Second
