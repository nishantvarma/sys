# state: a file each, for any tool to read

**What the tools share is in files, one address or one text each**, so any program can read it and change it, and each file but marks is a window's:

```
~/.local/state/sys/
├─ cur/       @3 none   this, an address (`doc/design/language.md`)
├─ prev/      @3 none   what cur was before, which - names
├─ these/     @3 none   what is chosen in fm, or p put there,
                         an address a line
├─ gone/      @3 none   a folder: what a word or a key took last, as it was,
                         and the texts that eds ended with unsaved
├─ said/      @3 none   a folder: what a terminal had said when e read it,
                         a text by the terminal's name
├─ unsaved/   @3 none   a folder: the text of each file that an ed holds
                         unsaved, by the file's path with \ for /: the
                         lenses and r read it, p puts into it
├─ desk/      @3 none   the text that its groups are drawn from
                         (`lib/desk/README.md`)
├─ shown/     @3        that text as its panes stand now
├─ unseen/    @3 none   what is out of sight, by process: it hears nothing.
                         In tmux the one that went last is first
├─ socket/    none      where sys's window is asked
└─ marks                what m kept, a line an address, for every window
```

@3 is a tmux window, and none is sys's. c says where cur is (`sh/c`), and `lib/state` says the same to the programs. It is on disk, for /tmp is swept, and $XDG_RUNTIME_DIR is emptied at logout.

fm shows the files that others write in these, and drops from it those that are gone; a line that a search found stays.

A file must not be read as another window's. sys's window has the one name, so it takes a lock that no two windows can hold, and only then removes what was unseen, the socket, what was chosen, where you were and what terminals had said, all left by a dead window, and moves what eds held unsaved to gone (`cmd/wm/5-host/06-start/02-own.go:/own makes/`). It leaves the desk, which opens as you left it, and the rest of gone, which may hold your only copy; w empties that (`sh/w`). It does so as it starts, for a crash runs nothing as it ends. tmux gives no name twice while its server runs, so there cur and prev are left, a line each, and said, which w empties too; a desk's own texts go with its window (`cmd/fr/1-tmux/07-open/02-leaves.go`). A new server counts from @0 again, so a window of it may start on an old this, until you point.

The case, carried through: an agent runs make in sys's window.

```
t %                            a shell, out of sight; it says %2
echo 'make; echo end-7 $?' | p %2
r %2 | tail                    again, till a line is end-7 and a number
r %2 | less                    every row, all of make's 3000 lines
```

## A terminal's name is the first number free

It is the first that names nothing in its group (`lib/desk/4-edit/25-free.go`): with 1, 2 and 7 there, the next is 3. So another group may have a 1 too, and there it is %web/1. A name is good while its line is there: one kept from a terminal that closed may be another's by now, and fr names says what runs there. On a tag it stands without its %, and the prefix's 5 goes to %5, in your group before others.

You may call it by any word, as t %api starts it or x %2 %api does later, for a name is the first thing on its line, and what runs there goes on by the new one (`lib/desk/5-run/15-heirs.go`).

## A terminal keeps what leaves its top

- The terminal keeps the rows, for only it sees one go: a row that a new line pushes off the top of the main screen (`lib/vt/5-screen/13-keep.go`). A row that a program deletes is no history, nor is a full-screen program's screen.
- It keeps 8192, then drops the oldest 1024 at once. A full history is some 6M.
- fr read gives the history, then the screen, in both hosts, so a program never scrolls (`cmd/fr/2-verbs/04-do/06-word.go:/capture-pane/`).
- A person goes back by the wheel, the edge or a drag (`doc/design/mouse.md:/## The edge goes back/`), and by shift with page up and home, as in any terminal. What is seen holds still while rows come in, and a key typed brings the end back. p does not, so an agent never moves a person's view (`lib/vt/6-view/06-scroll.go:/Scroll moves/`).
- Those keys and their opposites are the terminal's at its last row too, so that a prompt does not get one now and then. On the other screen, less's say, no row is kept, and they are the program's (`lib/vt/8-input/09-paged.go`, `tmux/conf:/shift goes back/`).
- What a terminal has said is a text, so e gives it to ed, and finding, selecting and copying by keys are ed's, which the hand knows already (`sh/e:/is a text too/`). The file is as the terminal was when e read it, in a folder that you alone can read, for a screen may show a secret. The prefix's [ says that e in the window; in tmux it is copy mode's, which finds and copies too.
