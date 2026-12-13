# fr: the frame, which lays the tools side by side

**fr, the program, only lays the tools out, and they run in it as they are**: fm moves between things, ed types one, and ol shows it in other ways. None of them knows the layout: what it wants of the frame it asks fr for by a name, as you would. A need goes into one of those first, and becomes a new piece only when it fits none.

```
frame    slots over a panel, written in a note that both hosts read
         (`cmd/fr/frame`)
slot     a place in the frame, by name; its tabs take turns in it
tab      one program, by name; the line over a slot names its tabs
panel    the slot shell, across the bottom; its tabs are terminals
```

The case, carried through: fm's cursor is on doc/design/view.md.

```
┌─────────────┬───────────────────────────────────────┐
│ fm          │ edit  render  diff  history  inspect  │
│ doc/design/ │                                       │
│ ❯view       │ view.md, as the tab shown has it      │
├─────────────┴───────────────────────────────────────┤
│ 1  2  +                                             │
│ $                                                   │
└─────────────────────────────────────────────────────┘

j               the next file is this, and the tab shown goes to it
Tab             the tab shown before: the render, then ed again
a tab's name    that tab, by a click
t % make        make, in a new terminal of the panel; it says its name, %4
esc             back to fm; from ed, which needs esc, it is q
```

The keys and the words are in `doc/usage.md`.

## Layout: a golden spiral, over the panel

The panel takes 38% of the height. Above it the first slot takes 62% of the room, at the right, and each one after it 62% of what is left, down and across in turn, so there are no sizes to set. A slot may write its share, as fm does, a side bar of 20% (`cmd/fr/1-frame/11-layout.go`). A hidden panel gives its room to the slots above it.

A slot shows one tab, or several together, side by side, or in the panel one above another: those that x names, or a new terminal with those in sight. Each keeps its own name there, so a split needs none. They stay until you ask for a tab that is out of sight, which then has the slot alone. Nothing is kept of a group you leave, for one sentence brings it again. Three together share the room alike in sys's window, and stand a half, a quarter and a quarter in tmux.

## Two hosts, one contract

A feature is in both hosts or in neither, but for a few keys that one host has alone (`doc/usage.md`). What a tab word means is decided once, in `lib/tabs/1-turn/06-turn.go:/func Turn/`, and each host carries it out its own way:

```
                     tmux                       sys's window
a slot               a pane                     a place that it draws
a tab out of sight   parked in a back session   kept by the window
a terminal           a pane                     its own, `lib/vt`
its label            an option of the pane      kept with the terminal
a word asked         a tmux command             a line on its socket
at the start         the shell you typed fr in  the panel is hidden
                     is the panel
```

A bare fr opens the frame in the host you are in: in tmux when typed there, else in sys's window, for a frame in tmux would open where nobody looks. Given a frame's note, it opens that in tmux. The eye starts on fm in both. In tmux a shell that shares its window stays where it is, and the frame gets a window of its own.

A program outside sys's window reaches it by name: FR_WINDOW=none fr tab. Each ask is answered with what it says, or why it does not (`cmd/window/5-host/11-ask/01-answer.go`).

## The eye: the pane your keys go to

```
point    the pointer crosses into a pane, or presses in one
name     a word says the pane: e, o %render
step     a key says it: ` o the next, ` ; the one before, ` and an arrow
```

- The pointer moves the eye by crossing into a pane, never by resting in it, or a hand that brushes the mouse would undo a key (`cmd/window/7-window/13-mouse/01-pointed.go:/crossed :=/`). In tmux that is an option of its own, focus-follows-mouse, for your tmux.conf to set.
- When a key or a word moves the eye, the pointer goes along, so the next click is there already (`sh/warp`, `cmd/window/7-window/08-draw/08-warp.go`).
- The backtick is the prefix, as tmux has it here, and sys's window copies tmux's keys under it, so one habit works in both (`doc/usage.md:/The prefix/`).

## What the window shows without a word

Each is a fact the window has already, drawn in a few pixels, and gone when it is no longer so. They are the window's alone, for tmux draws a pane's border from what it knows of that one pane, and none of the others in its slot.

```
the cursor         an I-beam that blinks, where your keys go, unless the
                   program asked for another; elsewhere an outline
a soft box         round the name of each tab in sight
a blue edge        at the foot of the box of the tab with your keys, or over
                   a slot of one tab, as fm's, which has no box; none is blue
                   while another window has the keys
a grey edge        over a slot of one tab without your keys
make on a tab      what runs in that terminal, but for a shell that waits, or
                   one with a label, which stands there in tmux too
a grey line        under the tab that Tab goes back to
⛶                  at the right end of a slot that f1 shows alone; a click on
                   it brings the frame back
a blue line        under the word you left clicked in a terminal, once it is
                   this, until the next key or click
a grey mark        at the right of a terminal that is scrolled back, where in
                   its rows you are; under the pointer it is a column wide,
                   to press or drag
a green mark       at the left of a row of fm, for a second: just written
a hand             the pointer is over a button
your taskbar       lit, when a terminal rings its bell and you are in another
                   window
```

A blink is a frame drawn twice a second, so it stops, lit, five blinks after the last key, and a window at rest draws nothing (`cmd/window/7-window/10-cursor/03-dark.go`).
