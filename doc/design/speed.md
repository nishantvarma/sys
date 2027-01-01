# speed: where a key's time goes

One move of the cursor in sys's window passes three places, and **each would cost about the size of what is shown**, a folder's tree or a file's text:

```
window     a view moves its cursor at once, and says which row; ed gets the key
program    the lens, or ed, makes the tree, marks it and sends it
window     it is read, and a picture is drawn
```

A held key comes 33 times a second. Past 30 ms for one, the keys queue, and the cursor goes on after you let go.

Eight rules keep it quick, in the order that a key meets them. Each was a cut, measured before and after on this machine, in December 2026. The lens, by j down the rows of cmd/ed/, 1332 nodes, and of the whole repository, 5556:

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

## The eight rules

1. What is out of sight hears nothing, and coming into sight is its news (`lib/watch/1-watcher/03-new.go:/func New/`). It reads the files then, so it misses nothing. Before, a move in fm was work for every name of the view: holding up for fifty rows took 6 s of CPU and started some 480 programs, most of them git, and it now takes 0.6 s and starts none.
2. A write of cur is one change to who follows it (`lib/state/2-file/04-put.go:/func Put/`, `sh/c:/fn put/`). It is written beside its folder and renamed into it, for in the folder each step of it was heard, and one move in fm had ed draw its text two or three times.
3. A folder's tree is made again only when something it was made from is newer, as make does (`cmd/ol/3-tree/10-stale.go`). What wakes a lens is mostly no change to its thing, cur written for one, and it read the whole folder again each time to find it the same.
4. A line of ed's keeps its node while it stands (`cmd/ed/7-loop/18-line/03-plain.go:/func (e *editor) plain/`). No row is written in place, so one at the same address is the same line, and is known without reading it.
5. A tree drawn again says its cursor alone, and one that a wake left as it was says nothing (`lib/tree/2-wire/11-draw.go:/func (s *stream) Draw/`). So a program that draws the tree it drew last must change nothing in it but the cursor (`lib/tree/1-node/03-view.go:/changes nothing in it but its cursor/`). What lights a part of the tree, as the diff's scope does, draws it whole. A text says the lines between those that stand at its start and at its end, for a key changes it in one place (`lib/tree/1-node/06-stand.go:/func Stand/`), so a jump sends the lines it passes. The window holds the whole text, for a click in a selection takes every line of it.
6. The window draws 5 ms after what wakes it (`cmd/wm/7-window/04-run.go`), for a program answers a key in less. So the key and its answer are one picture and not two: j in ed is on the screen in 12 ms and not 14, for half the CPU.
7. What a picture needs is worked out once for it, not once a row: the cursor's place (`lib/view/5-screen/10-row/01-paint.go:/func (v *Term) paint/`), and the lines of a text that is shown whole (`lib/view/5-screen/01-draw.go:/drawn again, its leaves stand/`).
8. X is sent the rows and the slots that changed, and no others (`lib/x11/2-asked/01-draw.go`). For a key that is a few rows of text, in 0.1 ms, where the whole picture, 1920 by 1080, takes 3.

The window draws the whole picture each time, on the CPU, in under 3 ms, and that stays so till a measure says that a key waits for it.

## What it holds

The window keeps the room that it sends a picture from (`lib/x11/2-asked/01-draw.go`). A malloc for each picture stays with every thread that Go drew on, 8 MB a thread at 1920 by 1080. Measured with a terminal that fills the screen 25 times a second for 35 seconds, in January 2027:

```
                          before   now
the window, in all        137 MB   51 MB
of it in such pieces      87 MB    8 MB
```

X keeps the picture too, 8 MB at 1920 by 1080, and shows it again wherever a window that lay over ours goes (`lib/x11/_x11.go:/put shows/`), with nothing sent for it. So a film's tab that the hand drags sends what a terminal's does, 2.5 MB a step on a screen of 1500 by 900, and not the whole picture each time, which would be 7.9.

## How to measure it again

```
the desk      fr on a tmux server and a home of its own, fm sent up 30 times a
              second: the CPU of each program and of what it starts, from /proc
the lens      ol read -s, in a scratch home, sent {"key":{"node":id}} for
              each row down: its CPU from /proc, and the size and the time of
              each draw
ed            ed -s on a long text, sent {"key":{"name":"j"}} each time it has
              drawn: the same three
the screen    the window on Xvfb, which keeps its pixels in a file (-fbdir), ed
              on a long text in it: the time from j sent until they change
the window    go test -bench on the trees the lens drew; and a desk of its
              tests sent j 30 times a second, for how long it moves after the
              last one
```
