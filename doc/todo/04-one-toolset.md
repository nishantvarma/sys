state: undecided

# one toolset for the scripts, not two

Do the scripts need two, Plan 9's sed and awk, which 9 puts first, and the system's? They do not: in a copy with the system's alone every test passed. For now both stay, for each script says in its first line whose tools it works by.

One can only be the system's, for build, install and needs run before plan9port is there, and Plan 9's test knows no link and no terminal. It changes 109 lines of `sh/`, so:

```
now    #!/usr/bin/env -S 9 rc    sed 's|,.*||'       /usr/bin/test -L $1
so     #!/usr/bin/env rc         sed -E 's|,.*||'    test -L $1
```

No program can then get the wrong tools, so u goes, and with it the rule on first lines in `sh/check` and the PATH that fr hides from tmux (`cmd/fr/2-tmux/01-run/01-tmux.go`). rc stays, and pause.

Two lines need more, and no test sees it: `sh/c:/fn quoted/` leaves a backslash in a name bare, for the system's sed has a - in a class only at its end, and `sh/w:/sort -k2/` goes by the locale.

It costs the -E, and awk is then the machine's own: with busybox's two tests fail, with mawk none. push and warp have no test, so they are tried by hand.
