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
├─ said/      @3 none   a folder: what a terminal had said when e read it,
                         a text by the terminal's name
├─ unsaved/   @3 none   which file ed holds unsaved
├─ text/      @3 none   that text: the lenses and r read it, p puts
                         into it
├─ unseen/    @3 none   the tabs out of sight, by process: they hear nothing
├─ socket/    none      where sys's window is asked
└─ marks                what m kept, a line an address, for every window
```

@3 is a tmux window, and none is sys's. c says where cur is (`sh/c`), and `lib/state` says the same to the programs. It is on disk, for /tmp is swept, and $XDG_RUNTIME_DIR is emptied at logout.

fm shows the files that others write in these, and drops from it those that are gone; a line that a search found stays.

A file must not be read as another window's. sys's window has the one name, so it takes a lock that no two windows can hold, and only then removes the unseen tabs, the socket, what was chosen, where you were and what terminals had said, all left by a dead window, and moves its unsaved text to gone (`cmd/window/5-host/06-start/02-own.go:/own makes/`). It leaves the rest of gone, which may hold your only copy; w empties it (`sh/w`). It does so as it starts, for a crash runs nothing as it ends. tmux gives no name twice while its server runs, so there cur and prev are left, a line each, and said, which w empties too. A new server counts from @0 again, so a window of it may start on an old this, until you point.

The case, carried through: an agent runs make in sys's window.

```
t %                            a shell, out of sight; it says %4
echo 'make; echo end-7 $?' | p %4
r %4 | tail                    again, till a line is end-7 and a number
r %4 | less                    every row, all of make's 3000 lines
```

## A terminal's name is the first number free

It is % and a number that no other tab has (`lib/tabs/1-turn/03-do.go`). In sys's window it is the first gap in the tab line, and the terminal opens in that place: with %1 %2 %7 open, the next is %3, after %2, so number and place agree up to the first gap. In tmux it is the pane's own id, which tmux never gives twice. A name is good while its terminal is open: one kept from a terminal that closed may be another's by now, and fr tab says what runs there. A bare number is a place: fr tab 2 is the second tab. Only a tab line shows a name without its %, as diff for %diff, so the tab that says 5 is %5, whatever its place, and the prefix's 5 goes to it.

Its label is a hint for you, api, which the prefix's comma asks for and fr tab says after a #. The terminal keeps it, and no file does, so the two end together: the number is given again, and an old label would come with it. %api says that terminal too, while no other is labelled so or runs an api.

## A terminal keeps what leaves its top

- The terminal keeps the rows, for only it sees one go: a row that a new line pushes off the top of the main screen (`lib/vt/5-screen/13-keep.go`). A row that a program deletes is no history, nor is a full-screen program's screen.
- It keeps 8192, then drops the oldest 1024 at once. A full history is some 6M.
- fr read gives the history, then the screen, in both hosts, so a program never scrolls (`cmd/fr/3-verbs/11-readverb.go:/capture-pane/`).
- A person goes back by the wheel, the edge or a drag (`doc/design/mouse.md:/## The edge goes back/`), and by shift with page up and home, as in any terminal. What is seen holds still while rows come in, and a key typed brings the end back. p does not, so an agent never moves a person's view (`lib/vt/6-view/06-scroll.go:/Scroll moves/`).
- Those keys and their opposites are the terminal's at its last row too, so that a prompt does not get one now and then. On the other screen, less's say, no row is kept, and they are the program's (`lib/vt/8-input/09-paged.go`, `tmux/conf:/shift goes back/`).
- What a terminal has said is a text, so e gives it to ed, and finding, selecting and copying by keys are ed's, which the hand knows already (`sh/e:/is a text too/`). The file is as the terminal was when e read it, in a folder that you alone can read, for a screen may show a secret. The prefix's [ says that e in the window; in tmux it is copy mode's, which finds and copies too.
