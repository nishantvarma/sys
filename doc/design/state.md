# state: a file each, for any tool to read

**What the tools share is in files, one address or one text each**, so any program can read it and change it, and each file but marks is a window's:

```
~/.local/state/sys/
├─ cur/       @3 none   this, an address (`doc/design/language.md`)
├─ prev/      @3 none   what cur was before, which - names
├─ these/     @3 none   what is chosen in fm, or p put there,
                         an address a line
├─ gone/      @3 none   a folder: what a word or a key took last, as it was,
                         or the text ed ended with unsaved
├─ unsaved/   @3 none   which file ed holds unsaved
├─ text/      @3 none   that text: the lenses and r read it, p puts
                         into it
├─ unseen/    @3 none   the tabs out of sight, by process: they hear nothing
├─ socket/    none      where gio's window is asked
└─ marks                what m kept, a line an address, for every window
```

@3 is a tmux window, and none is gio's. c says where cur is (`sh/c`), and `lib/state` says the same to the programs. It is on disk, for /tmp is swept, and $XDG_RUNTIME_DIR is emptied at logout.

fm shows the files that others write in these, and drops from it those that are gone; a line that a search found stays.

A file must not be read as another window's. gio's window has the one name, so it takes a lock that no two windows can hold, and only then removes the unseen tabs, the socket, what was chosen and where you were, all left by a dead window, and moves its unsaved text to gone (`cmd/gio/5-host/07-start/02-own.go:/own makes/`). It leaves the rest of gone, which may hold your only copy; w empties it (`sh/w`). It does so as it starts, for a crash runs nothing as it ends. tmux gives no name twice while its server runs, so there cur and prev are left, a line each. A new server counts from @0 again, so a window of it may start on an old this, until you point.

The case, carried through: an agent runs make in gio's window.

```
t %                            a shell, out of sight; it says %4
echo 'make; echo end-7 $?' | p %4
r %4 | tail                    again, till a line is end-7 and a number
r %4 | less                    every row, all of make's 3000 lines
```

## A terminal's name is never given again

It is % and a number that no tab had before (`lib/tabs/1-turn/02-do.go`): tmux's own pane id, and in gio's window a count, so after %4 closes the next is %5. A bare number is a place: fr tab 2 is the second tab.

## A terminal keeps what leaves its top

- The terminal keeps the rows, for only it sees one go: a row that a new line pushes off the top of the main screen (`lib/vt/5-screen/13-keep.go`). A row that a program deletes is no history, nor is a full-screen program's screen.
- It keeps 8192, then drops the oldest 1024 at once. A full history is some 6M.
- fr read gives the history, then the screen, in both hosts, so a program never scrolls (`cmd/fr/3-verbs/11-readverb.go:/capture-pane/`).
- The wheel scrolls it, for a person. What is seen holds still while rows come in, and a key typed brings the end back. p does not, so an agent never moves a person's view (`lib/vt/6-view/04-scroll.go:/Scroll moves/`).
