# sys

What bites an agent here and is written nowhere else; the rest is a pointer. A fact a person needs too lives in README.md, in doc/ or in the README.md beside its code, once.

- read first: README.md, whose list of parts names the note of each; doc/design/direction.md, doc/design/language.md; the note of the part you work on, lib/desk/README.md for the desk; the doc/todo leaf you work on, where there is one
- tangle: Go is chunk files, a declaration each, stitched into one file (`doc/arch.md:/Programs are trees of small files/`); edit the chunks, never a tangled main.go; `./build` tangles, vets and installs into bin/
- rc: sh/ runs under plan9port's rc, so sed, awk and grep are Plan 9's (sed groups are `(...)`, awk counts bytes, test -t knows no terminal and -L no link, so /usr/bin/test there); a script's first line says whose tools it works by, and spawn and pause start what is the user's (`doc/usage.md:/whose tools/`); a script in bin/ called by a relative path fails, by an absolute one works; `which`, not `whatis`
- keys: ? is made from the key table, `doc/usage.md` by hand, and nothing else lists keys; when a key changes, change it there
- tests: one rule a test, each case its exact want (`doc/rule/programming/tests`); run a package's own, `go test ./cmd/<p>/test/`, after `./build`, for a lib's and the window's read what it tangles; `sh/check` runs everything and is slow, so once, at the end
- side effects: none outside the repo. a test runs on a temporary HOME and its own tmux socket, never the user's: it sets TMUX_TMPDIR to that HOME and empties DISPLAY, for with only $TMUX empty tmux asks the user's own server, and a broken ol opened 15 panes there (`cmd/ol/test/ol_test.go:/func command/`); build writes bin/ only, and install alone installs; ~/.local/state/sys holds the user's own data (cur, marks), so a format change converts it, never drops it
- needs: one table, `needs`; build says what is missing, and install, the one command with side effects, gets it
- todo: a leaf an item, and only what is still to do: `state:` its first line; built, its why goes into the design note, its use into `doc/usage.md`, and the leaf goes; one dropped just goes (`doc/design/todo.md`)
- design notes: what is there, and its why; never what is not there, was dropped or may come, unless the user asks for it
- history: one commit, base; a change amends it and is pushed with --force-with-lease, never a new commit
