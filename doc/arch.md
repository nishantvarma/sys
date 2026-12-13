# sys: the architecture

sys is a loop round one file. A word you point at is resolved to an
address and written to cur; the programs that follow cur go to the thing
it names and say what it holds; a view draws that as words, and you
point again.

```
you ─ a word ─► resolve ─► cur ─► follow ─► read ─► draw ─► you
                sh/c       a file fm, ed,   by its  terminal,
                                  the lens  kind    window, page
└───────── say ──────────┘      └────────── show ──────────────┘
```

The case, carried through: grep in the frame's shell prints
`doc/design/mouse:3`, and you left-click it.

## The data: two questions, two answers

Everything else exists to set one of these or to draw the other.

| question       | answer            | shape                            | kept                        |
| -------------- | ----------------- | -------------------------------- | --------------------------- |
| which thing?   | cur, one a window | an address: `doc/design/mouse:3` | `~/.local/state/sys/cur/@3` |
| what is in it? | a tree of nodes   | id, kind, text, kids             | a message, never a file     |

- The thing itself is a file or a folder in one tree, which runs on down
  into a note's parts, so an address reaches from the root to a line.
- A node says what it is, its kind, and never how it looks
  (`doc/design/view:/Kinds, never looks/`).

## The case, hop by hop

| hop     | what happens                                                     | owner                                                        |
| ------- | ---------------------------------------------------------------- | ------------------------------------------------------------ |
| gesture | tmux puts the word under the pointer in a pane option, runs p -c | `tmux/conf:/left click is select/`                           |
| resolve | c finds the file, and writes its address to cur whole            | `sh/c:/temp then rename/`                                    |
| follow  | fm -f, ed -f and the lens watch cur's folder and wake            | `lib/watch/1-watcher`                                        |
|         | fm opens doc/design/ and lands on mouse; ed shows line 3         | `cmd/fm/2-actions/25-seek.go`, `cmd/ed/5-editor/16-chase.go` |
| read    | the lens picks a reader by kind: a note, so its parts            | `cmd/ol/4-render/02-readers.go:/var readers/`                |
| draw    | each program sends its tree; the view picks each kind's look     | `lib/view/1-term/02-looks.go:/var looks/`                    |

The other two buttons add one hop each, after resolve (`doc/design/mouse`):

- Right click, look: p hands the address to e or o, which ask studio for
  the slot named for the verb, and the keys go there (`sh/p`, `sh/o`).
- Middle click, do: studio pastes it at the shell's prompt, and cur
  stays (`cmd/studio/3-verbs/17-handverb.go`).

## The parts, outside in

Each layer knows the one below it by name and nothing above it.

| layer    | piece                                  | holds                                         |
| -------- | -------------------------------------- | --------------------------------------------- |
| host     | tmux, or gio's window                  | panes, the pointer, where keys go             |
| frame    | studio, from `cmd/studio/frame`        | slots and their tabs, by name                 |
| verbs    | c e m o p r v, in `sh/`                | text to an address, an address to a program   |
| state    | `lib/state/`                           | cur, m's log, ed's unsaved text, gio's socket |
| programs | fm, ed, the lens                       | the data, the cursor, the selection           |
| readers  | `lib/outline/`                         | a thing's tree, by its kind                   |
| views    | `lib/view/` on `lib/tty/`, gio, a page | how each kind looks; keys and clicks as ideas |

A program sits in the middle of the loop and faces both ways: it turns
cur into nodes, and a move of its cursor back into cur
(`cmd/fm/3-main/24-say.go`).

## What crosses a boundary

Only plain data, so any piece can be another process, and a view can be
a terminal, a window or a page.

| between              | carried as                                       | where                                                        |
| -------------------- | ------------------------------------------------ | ------------------------------------------------------------ |
| a click and p        | a pane option, never a command                   | `tmux/conf:/never in the command/`                           |
| anyone and cur       | one line in a file, renamed into place           | `lib/state/2-file`                                           |
| a verb and m         | a line of the log: the time, verb and address    | `sh/m`                                                       |
| a program and a view | a JSON line: draw, ask, copy; key, answer, size  | `lib/outline/2-wire/01-msg.go:/msg is one line on the wire/` |
| ed and the lens      | the text ed holds unsaved, a file                | `cmd/ed/7-loop/14-share.go`                                  |
| studio and gio       | a JSON line on the window's socket, and one back | `cmd/studio/3-verbs/15-ask/01-ask.go`                        |

## Two hosts, the same jobs

| job                | tmux                     | gio's window                                 |
| ------------------ | ------------------------ | -------------------------------------------- |
| a slot             | a pane                   | a place it lays out itself                   |
| a program's view   | the terminal it runs on  | a pipe, fm -s, drawn in pixels               |
| the word clicked   | tmux's mouse_word        | `lib/outline/8-click/08-word.go:/func Word/` |
| a tab out of sight | parked in a back session | kept by the window                           |
| what studio asks   | tmux commands            | the window's socket                          |
| a shell            | a pane                   | its own terminal, `lib/vt/`                  |

## What keeps it so

| rule                                                   | the check                                                                                 |
| ------------------------------------------------------ | ----------------------------------------------------------------------------------------- |
| cur is all the panes share                             | kill every view and c, o, e still work                                                    |
| a program never knows its frame or its view            | gio runs fm, ed and the lens as they are (`cmd/gio/README`)                               |
| the hosts differ only where one cannot do as the other | how a thing looks is `lib/view/`'s, which both draw (`cmd/gio/2-look/02-list/01-list.go`) |
| a lens reads the thing, never another lens             | no key types in one (`doc/design/lens:/Read, never typed/`)                               |
| a key reads, hands its row to a verb, or acts in place | each of a view's keys is a case of the act rule (`doc/design/lens:/the act rule/`)        |
| one table opens everything                             | fm's o, the verb and the right click all run `sh/o`                                       |
| text on the screen is never a command                  | it goes as a paste; Return is yours (`doc/design/mouse`)                                  |
| ed's text lives in `cmd/ed/1-buffer` alone             | ./build stops on a stray reach                                                            |
| go reads a package's kept file, not its chunks         | check says where the two differ (`sh/check:/-- tangled/`)                                 |
| every reference in this file opens                     | `sh/check` doc/arch.md                                                                    |
