# speed: where a key's time goes

One move of the cursor in gio's window passes three places, and **each would cost about the size of what is shown**, a folder's tree or a file's text:

```
window     a view moves its cursor at once, and says which row; ed gets the key
program    the lens, or ed, makes the tree, marks it and sends it
window     it is read, and a frame is drawn
```

A held key comes 33 times a second. Past 30 ms for one, the keys queue, and the cursor goes on after you let go.

Six rules keep it quick, in the order that a key meets them. Each was a cut, measured before and after on this machine, in December 2026. The lens, by j down the rows of cmd/ed/, 1332 nodes, and of the whole repository, 5556:

```
                          before          now
the lens, a move          74 and 228 ms   4 and 6 ms
the window, a key         5 and 22 ms     2 and 5 to 9 ms
the window, a draw read   2.3 and 10 ms   0.1 and 0.5 ms
```

ed, by j held for three seconds in a text of 5897 lines, on two cores while the laptop ran slow. At its full speed the first two were 8 and 15 ms before, and are 2 and 11 now, so compare only runs made one after the other:

```
                          before   now
ed, a key                 22 ms    3 ms
the window, a key         42 ms    15 ms
sent for it               928 KB   0.4 KB
moving after the release  370 ms   12 ms
```

## The six rules

1. A tab out of sight hears nothing, and coming into sight is its news (`lib/watch/1-watcher/03-new.go:/func New/`). It reads the files then, so it misses nothing. Before, a move in fm was work for every tab of the view: holding up for fifty rows took 6 s of CPU and started some 480 programs, most of them git, and it now takes 0.6 s and starts none.
2. A write of cur is one change to who follows it (`lib/state/2-file/04-put.go:/func Put/`, `sh/c:/fn put/`). It is written beside its folder and renamed into it, for in the folder each step of it was heard, and one move in fm had ed draw its text two or three times.
3. A folder's tree is made again only when something it was made from is newer, as make does (`cmd/ol/3-tree/10-stale.go`). What wakes a lens is mostly no change to its thing, cur written for one, and it read the whole folder again each time to find it the same.
4. A line of ed's keeps its node while it stands (`cmd/ed/7-loop/02-line/02-plain.go:/func (e *editor) plain/`). No row is written in place, so one at the same address is the same line, and is known without reading it.
5. A tree drawn again says its cursor alone (`lib/outline/2-wire/09-draw.go:/func (s *stream) Draw/`). So a program that draws the tree it drew last must change nothing in it but the cursor (`lib/outline/1-node/03-view.go:/changes nothing in it but its cursor/`). What lights a part of the tree, as the diff's scope does, draws it whole. A text says the lines between those that stand at its start and at its end, for a key changes it in one place (`lib/outline/1-node/06-stand.go:/func Stand/`), so a jump sends the lines it passes. The window holds the whole text, for a click in a selection takes every line of it.
6. What a frame needs is worked out once a frame, not once a row: the cursor's place (`lib/view/5-screen/12-row/01-paint.go:/func (v *Term) paint/`), and the lines of a text that is shown whole (`lib/view/5-screen/01-draw.go:/drawn again, its leaves stand/`).

gio's window draws its letters on the CPU, and that stays so till a measure says that the time goes there.

## How to measure it again

```
the frame     fr on a tmux server and a home of its own, fm sent up 30 times a
              second: the CPU of each program and of what it starts, from /proc
the lens      ol render -s, in a scratch home, sent {"key":{"node":id}} for
              each row down: its CPU from /proc, and the size and the time of
              each draw
ed            ed -s on a long text, sent {"key":{"name":"j"}} each time it has
              drawn: the same three
the window    go test -bench on the trees the lens drew; and a frame of its
              tests sent j 30 times a second, for how long it moves after the
              last one
```
