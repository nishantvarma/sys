state: undecided

# use one toolset for the scripts

The scripts have two, Plan 9's sed and awk, which 9 puts first, and the system's. The system's alone will do, and only it can, for build, install and needs run before plan9port is there.

```
now    #!/usr/bin/env -S 9 rc    sed 's|,.*||'       /usr/bin/test -L $1
so     #!/usr/bin/env rc         sed -E 's|,.*||'    test -L $1
```

It changes 109 lines of `sh/`. Then no script gets the wrong tools, and u goes, the rule on first lines in `sh/check`, and the PATH that fr hides from tmux (`cmd/fr/1-tmux/01-run/01-together.go`). rc and pause stay.

- Tried on a copy, every test passed. Two lines need more that no test sees: `sh/c:/fn quoted/`, for a - in a class, and `sh/w:/sort -k2/`, for the locale. push and warp are tried by hand.
- awk is then the machine's own: two tests fail with busybox's, and none with mawk.
