# sys: the architecture

sys is a loop round one file. A word you point at is resolved to an address and written to cur; the programs that follow cur go to the thing it names and say what it holds; a view draws that as words, and you point again.

```
you ─ a word ─► resolve ─► cur ─► follow ─► read ─► draw ─► you
                sh/c       a file fm, ed,   by its  terminal,
                                  the lens  kind    window, page
└───────── say ──────────┘      └────────── show ──────────────┘
```

The case, carried through: grep in the frame's shell prints `doc/design/mouse.md:3`, and you left-click it.

## The data: two questions, two answers

Everything else exists to set one of these or to draw the other.

| question       | answer            | shape                            | kept                        |
| -------------- | ----------------- | -------------------------------- | --------------------------- |
| which thing?   | cur, one a window | an address: `doc/design/mouse.md:3` | `~/.local/state/sys/cur/@3` |
| what is in it? | a tree of nodes   | id, kind, text, kids             | a message, never a file     |

- The thing itself is a file or a folder in one tree, which runs on down into a note's parts, so an address reaches from the root to a line.
- A note's structure is its indentation, or its Markdown headings and lists. So there is one tree of everything, from the top of the repository through folders and files to one item in a note: fm walks the folders, ed edits a file, and ol shows what is inside one.
- A node says what it is, its kind, and never how it looks (`doc/design/view.md:/Kinds, never looks/`).

## The case, hop by hop

| hop     | what happens                                                     | owner                                                        |
| ------- | ---------------------------------------------------------------- | ------------------------------------------------------------ |
| gesture | tmux puts the word under the pointer in a pane option, runs click -c | `tmux/conf:/left click is select/`                           |
| resolve | c finds the file, and writes its address to cur whole            | `sh/c:/temp then rename/`                                    |
| follow  | fm, ed and ol, given no name, wake on cur while in sight         | `lib/watch/1-watcher`                                        |
|         | fm opens doc/design/ and lands on mouse; ed shows line 3         | `cmd/fm/4-actions/02-go/05-seek.go`, `cmd/ed/5-editor/06-follow/01-follow.go` |
| read    | the lens picks a reader by kind: a note, so its parts            | `cmd/ol/4-render/02-readers.go:/var readers/`                |
| draw    | each program sends its tree; the view picks each kind's look     | `lib/view/1-term/11-looks.go:/var looks/`                    |

The other two buttons add one hop each, after resolve (`doc/design/mouse.md`):

- Right click, look: c runs the first verb of its kind, o for a file, which asks fr for the tab that shows it, and the keys go there (`sh/click`, `sh/o`).
- Middle click, do: fr pastes it at the shell's prompt, and cur stays (`cmd/fr/3-verbs/10-hand/01-handverb.go`).

## The parts, outside in

Each layer knows the one below it by name and nothing above it.

| layer    | piece                                    | holds                                         |
| -------- | ---------------------------------------- | --------------------------------------------- |
| host     | tmux, or sys's window                    | panes, the pointer, where keys go             |
| frame    | fr, from `cmd/fr/frame`                  | slots and their tabs, by name                 |
| verbs    | c d e h i m o p r t x X y, in `sh/`      | text to an address, an address to a program   |
| state    | `lib/state/`                             | cur and the lists, unsaved text, the socket   |
| programs | fm, ed, the lens                         | the data, the cursor, the selection           |
| readers  | `lib/format/`                            | a thing's tree, by its kind                   |
| views    | `lib/view/`, on `lib/tty/` or `lib/win/` | how each kind looks; keys and clicks as ideas |

A program sits in the middle of the loop and faces both ways: it turns cur into nodes, and a move of its cursor back into cur (`cmd/fm/5-run/08-say.go`).

## What crosses a boundary

Only plain data, so any piece can be another process, and a view can be a terminal or a window.

| between              | carried as                                       | where                                                        |
| -------------------- | ------------------------------------------------ | ------------------------------------------------------------ |
| a click              | a pane option, never a command                   | `tmux/conf:/never in the command/`                           |
| anyone and cur       | one line in a file, renamed into place           | `lib/state/2-file`                                           |
| m and any program    | a line of marks: an address                      | `sh/m`                                                       |
| a program and a view | a JSON line: draw, ask, copy; key, answer, size  | `lib/outline/2-wire/01-msg.go:/Msg is one line on the wire/` |
| ed and the lens      | the text ed holds unsaved, a file                | `cmd/ed/7-loop/14-share.go`                                  |
| fr and the window    | a JSON line on the window's socket, and one back | `cmd/fr/3-verbs/02-ask/01-ask.go`                        |
| the window and X     | a picture; key, mouse, size                      | `lib/win/1-win/01-window.go`                             |

## Two hosts, the same jobs

| job                | tmux                     | sys's window                                 |
| ------------------ | ------------------------ | -------------------------------------------- |
| a slot             | a pane                   | a place it lays out itself                   |
| a program's view   | the terminal it runs on  | a pipe, fm -s, drawn in pixels               |
| the word clicked   | tmux's mouse_word        | `lib/outline/5-click/07-word.go:/func Word/` |
| a tab out of sight | parked in a back session | kept by the window                           |
| what fr asks       | tmux commands            | the window's socket                          |
| a shell            | a pane                   | its own terminal, `lib/vt/`                  |

## The folders

```
cmd/       the programs, a folder each
doc/       the writing: how to use it, how it is made, why, what comes next
lib/       the packages they share
sh/        the scripts the keys and buttons run, mostly in rc, Plan 9's shell
tmux/      the tmux half: the mouse buttons
build      tangles and builds everything into bin/
fmt        formats the tree in place
install    gets what is missing, builds, and gives the window its icon
needs      says what is missing
```

### Programs, in `cmd/`

- **ed**: a modal editor in kakoune's style. With no file it edits whatever cur names, and follows it while nothing is unsaved.
- **fm**: a single-pane file manager with vim keys. It remembers the cursor in each folder, and hands work to your own tools. With no path it follows cur.
- **fr**: the frame, as tmux panes or in sys's window.
- **ol**: the viewer: the thing at cur as an outline, its git diff, its history, or what can be done to it. It is a tab in the frame, and runs alone in any terminal; `ol -p` prints the same thing once, as text.
- **tangle**: stitches a tree of small files into one Go file.
- **window**: sys's own desktop window, with terminals of its own (`cmd/window/README.md`).

### Shared packages, in `lib/`

- **char**: NL, TAB and the like, the characters a string shows only by an escape
- **format**: all that knows a format: a reader each for notes, Go and Python, and what = does to prose
- **outline**: the tree every view draws, of any text by its indent, and the messages that carry it
- **palette**: the colours, by role, and a terminal's 16
- **picture**: draws a Mermaid flowchart in runes, text in and text out
- **prompt**: a block of lines, typed as a program at its prompt takes it
- **state**: where a window's own files live: cur, ed's unsaved work
- **tabs**: what the tab words mean, the same in tmux and in sys's window
- **tty**: the terminal layer: raw mode, escape codes, keys and clicks
- **view**: the tree drawn on a terminal, and the keys every view shares
- **vt**: a terminal emulator ported from st, for sys's window
- **watch**: tells a program when files change, which is how tools follow cur
- **win**: a window as the program in it knows it: a picture to show, and keys and the mouse
- **x11**: lib/win's window on X

## Programs are trees of small files

sys's Go is written for tangle. Every program, and every shared package, is a folder tree where **each file holds one Go declaration**, named for its place: `cmd/ed/3-mode/06-normalmode/04-key/02-key.go` is normal mode's key handler. A root file, `cmd/ed/_main.go`, takes the pieces in at its `<<others>>`, and tangle stitches the tree into one Go file.

So you read a program in fm, a folder at a time, and edit it in ed, a declaration at a time. The same tools you use for everything else are the tools for reading sys itself. Tests stay plain Go, in a `test/` folder beside the tree they test, as a user of it: `cmd/ol/test`, `lib/tabs/test`.

## What keeps it so

| rule                                                   | the check                                                                                    |
| ------------------------------------------------------ | -------------------------------------------------------------------------------------------- |
| cur is all the panes share                             | kill every view and c, o, e still work                                                       |
| a program draws without knowing its frame or its view  | the window runs fm, ed and the lens as they are (`cmd/window/README.md`)                     |
| the hosts differ only where one cannot do as the other | how a thing looks is `lib/view/`'s, which both draw (`cmd/window/2-look/02-list/01-list.go`) |
| the window knows no X                                  | its tests run it on a window in memory (`cmd/window/test/host_test.go:/memory is/`)          |
| a format is known in one place                         | take away `lib/format` and the lines of ol and ed that name it, and all else works           |
| a lens reads the thing, never another lens             | no key types in one (`doc/design/lens.md:/Read, never typed/`)                               |
| a key reads, hands its row to a verb, or acts in place | each of a view's keys is a case of the act rule (`doc/design/lens.md:/the act rule/`)        |
| one table opens everything                             | fm's o, the verb and the right click all run `sh/o`                                          |
| text on the screen is never a command                  | it goes as a paste; Return is yours (`doc/design/mouse.md`)                                  |
| ed's text lives in `cmd/ed/1-buffer` alone             | ./build stops on a stray reach                                                               |
| a program tells its view what to copy, and never X     | ./build stops on a stray call                                                                |
| go reads a package's kept file, not its chunks         | check says where the two differ (`sh/check:/-- tangled/`)                                    |
| every reference in this file opens                     | `sh/check` doc/arch.md                                                                       |
