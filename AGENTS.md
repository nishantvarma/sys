# sys

What bites an agent here and is written nowhere else; the rest is a
pointer. A fact a person needs too lives in README.md or doc/, once.

- read first: README.md, doc/design/direction, the doc/todo leaf you work on
- tangle: Go is chunk files, a declaration each, stitched into one file
  (`README.md:/Programs are trees of small files/`); edit the chunks, never
  a tangled main.go; `./build` tangles, vets and installs into bin/
- rc: sh/ runs under plan9port's rc, so sed, awk and grep are Plan 9's
  (sed groups are `(...)`, awk counts bytes); a script in bin/ called by
  a relative path fails, by an absolute one works; `which`, not `whatis`
- keys: ? is made from the key table, a cheatsheet by hand; when a key
  changes, grep every cheatsheet for it, not its program's alone
- tests: one rule a test, each case its exact want
  (`doc/rule/programming/tests`); run a package's own,
  `go test ./cmd/<p>/test/`, and gio's by `cmd/gio/build test`, for its
  tags; `sh/check` runs everything and is slow, so once, at the end
- side effects: none outside the repo. a test runs on a temporary HOME
  and its own tmux socket, never the user's; build writes bin/ only, and
  install alone installs; ~/.local/state/sys holds the user's own data
  (cur, the log), so a format change converts it, never drops it
- needs: one table, `needs`; build says what is missing, and install,
  the one command with side effects, gets it
- todo: a leaf an item; `state:` its first line, and a `done:` line when
  built (`doc/todo/04-studio/14-click`)
- history: one commit, base; a change amends it and is pushed with
  --force-with-lease, never a new commit (the user, 2026-12-15)
