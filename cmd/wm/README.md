wm: a desk in a window of its own, beside the terminal, and the check that sys's programs need no terminal: fm, ed and the lens run here as they are, each at the end of a pipe (-s), and what is no text is laid out by lib/view, the terminal's own view, whose lines this draws as runs (`lib/view/5-screen/04-lines.go:/Lines is the screen/`). Any other program, a shell say, runs in a terminal of the window's own, st's as lib/vt has it, on a pty, and each view has one behind it, its console, for what it runs.

```
fr -w [thing]         the desk, opened at thing: handed to
                      the window running, else a new one on its
                      folder, laid out as the desk's text says
                      (`lib/desk/_desk.go`); outside tmux a bare
                      fr is the same
fr -w -l [thing]      the same, a new window light, in acme's
                      colours, its programs with it
                      (`lib/look/1-palettes/03-light.go`); dark without
wm -k                 the window's keys, a line each, as ` ? shows them
```

The tests and the window run the fm, ed and fr in bin/, and the text is in `DejaVuSansMono.ttf`. ./build needs the C headers of freetype2, fontconfig and X for it, and builds the rest without, where they are missing.

## What is where, a folder a layer, a file a declaration

```
1-face      text by freetype, sharp as the terminal's
            and, for a rune DejaVu lacks, in the font
            fontconfig finds for it, as st falls back:
            a rune two columns wide that the face lacks,
            an emoji, in a colour font, its picture fit to
            two cells (fonts-noto-color-emoji), and any
            other rune, the window's own ⛶ among them, or
            an emoji no colour font holds, in an outline
            font, in the text's colour (fonts-symbola); a
            line or a block, ─ to ▟, is drawn to the
            cell's own edges, so it joins the next, as
            alacritty draws it, but for a dashed line or a
            diagonal, which are the font's
2-look      ed's text, and lib/view's lines, as strips
3-model     a program as the window holds it: lib/view for a
            folder or the lens, a text drawn here
4-term      a terminal, a shell's or a program's console: its pty,
            what runs there, its screen as strips
5-host      the desk as its text has it, and what runs for each name
6-mouse     the three buttons and the wheel, as on the terminal
7-window    the window: input, drawing and the hand that moves the
            groups, on lib/win, which is all it knows of the desktop
```

How to use it is `doc/usage.md`, why a desk is as it is, `lib/desk/README.md`, and what the buttons mean, `doc/design/mouse.md`. What fm runs, fzy for its finders say, runs on fm's console, which comes to the front of fm's group while it writes there (`doc/design/view.md:/The console/`).

Closing the window ends what runs in it, and leaves its desk for the next one. What ed has not saved is then in gone (`doc/design/state.md`).

## The desk, in the window

The window beside tmux, in one table, is in `lib/desk/README.md:/## Two hosts/`.

A program outside the window reaches it by name, FR_WINDOW=none fr names, and each ask is answered with what it says, or why it does not (`cmd/wm/5-host/11-ask/01-answer.go`).

## A tab that another program fills

A terminal tab has a slot, a place in our window for another program's. Its number is $WINDOWID, the name by which xterm and st tell what runs in them of their window. So a film is a line of the desk: `video  mpv --wid=$WINDOWID talk.mkv`. A view has no slot, for what it runs is to write on its console.

- The tab's terminal covers the slot till a program shows a window there, and again once none does, for it is a terminal still (`doc/design/words.md:/is a terminal still/`).
- **Where a slot is follows from the picture.** The window draws from the ground up, and notes each tab's place and then what it draws over that: the tab's own terminal, a group, the desk's tag (`cmd/wm/7-window/08-draw/13-cover.go`). X shows what is left, so no program hides what the picture has on top, and the slots need no order among them.
- A slot has its tab's size from the start, for a program may ask that only once. Each window there has all of it, and the last lies on top. They go with the line, and what runs in it is hung up on, as by a terminal that closes.
- **X's focus follows the eye.** There is one fact, the eye, and the window says after each picture who has the keys (`cmd/wm/7-window/12-input/18-listen.go`): the program in the slot, or sys itself, where none there takes keys, as mpv with --vo=x11, which reads its terminal. A program that takes the focus by itself loses it at once (`lib/x11/3-heard/07-focused.go`), and the focus of another window is left alone.
- **The prefix is heard over it**, for X gives the window the backtick first, and after that every key till the next is done. X holds what you type meanwhile, so the letters after ` o land where the eye went, and who says fr go %video can type to it at once. Nothing is held while nothing is asked, so a menu or the lock has every key.
- **No hold outlasts half a second** (`lib/x11/3-heard/18-holds.go`). The window may wait for the desk's lock or a slow disk, and your keyboard does not wait along: what you type then goes to the program that had it.

## A window that comes by itself

As the window manager, wm -m, the window has all of the screen and lies under each other. X asks it before it shows one, and that comes in a slot of its own, so all that holds of a slot holds here: where it is, what covers it, and who has the keys (`lib/x11/3-heard/22-comes.go`).

- **A tab is what a line runs, whichever way that draws.** A window lies over the terminal of the line that started it, which is the one whose session its program is in, if that has none yet. X says which process made it, for what a program says itself is its own count in a sandbox. But what you ask for at a prompt is not the prompt's, so a return typed there tells the two apart (`cmd/wm/5-host/14-others/04-seat.go`).
- **Any other has a line that wm writes**, `zathura  0x2c00007`, which starts nothing. Which windows there are X knows, and which lines the text; before each picture the two are brought together, a step at a time, what goes first (`cmd/wm/5-host/14-others/03-seats.go`). So a start after a crash is no case of its own, for X has put every window back on the screen.
- **A dialog and a splash have no line**, for they are a part of a tab: they lie over it, and where that goes they go. A dialog says which window it is of; where that has gone it is a window as any other. Your keys are in the one of the tab that was used last, and never in a splash (`cmd/wm/5-host/14-others/12-keyed.go`).
- **The whole screen is the tab's with your keys**, and no line says it, for it is a wish of the moment and no place that you gave. So whatever moves your keys gives the desk back (`cmd/wm/5-host/14-others/14-asked.go`).
- **No window is ended, but asked.** Only its program knows what it holds unsaved, and to cut that off from X would end its other windows too. So X asks, waits two seconds, and says what is there yet (`cmd/wm/5-host/15-endings/04-closes.go`). Only the windows there as you said it are asked, for one that comes then may be the question whether to save, and to close that would answer it. A dialog goes first, for its window may not hear till then; and where one cannot be asked none is, or you would lose half. The program is not hung up on as its line goes, for it may still write, or have another window.
- **To take a line out of the text asks nothing**, or an editor that saves an older text would close what came since; its window has a line again.
- **The desk ends as fm ends well**, by your q, and when each window and its program have gone, but for a splash, which nobody asks. A fault in fm closes nothing (`cmd/wm/5-host/15-endings/07-ended.go`).
- **A text that cannot be read or written costs no window.** There is no other to mend it from, so the desk goes on in memory, and words and windows change that. The text stays as it is, and wins as soon as another hand has mended it (`cmd/wm/5-host/10-follow/14-load.go`).
- **A window that hides as it asks to show is none.** X had nothing to hide, so only its program says so, and it is looked for while X does nothing else (`lib/x11/3-heard/22-comes.go`).
- **A slot around a window ends with that, and never for a picture.** A window may hide and show at once, and the picture was made between the two (`lib/x11/2-asked/11-place.go`).

## The eye: where your keys go

```
point    the pointer crosses into a tab, or presses on one
name     a word says it: e, o %read
step     a key says it: ` o for the next, ` tab for the one before, ` and an
         arrow for the one that way
```

- The pointer moves the eye by crossing into a tab, never by resting on it, or a hand that brushes the mouse would undo a key (`cmd/wm/7-window/13-mouse/01-pointed.go:/p != before/`). In tmux that is an option of its own, focus-follows-mouse, for your tmux.conf to set.
- So it is for a tab that another program fills: one that comes under a pointer at rest does not take the eye, and a press in it gives it, and is then the program's (`cmd/wm/7-window/13-mouse/01-pointed.go:/v.release/`).
- When a key or a word moves the eye, the pointer goes along, so the next click is there already. A click on a name of the bottom row moves the eye and leaves the pointer, for that is in your hand. In tmux `sh/warp` does that.
- The backtick is the prefix, as tmux has it here, and the window copies tmux's keys under it, so one habit works in both, but where sys has a word of its own for the key: ` ] and ` [ are o %] and o %[, and ` e is e % (`doc/usage.md:/### The prefix/`).

## The hand writes the text

**A button that goes down on a tag, an edge or the ground is the hand's**, and any other press is for the program under it (`cmd/wm/7-window/14-hand/03-taken.go`). A tag is a row as wide as its group, under its upper line, so you see what to take it by, and the pointer's shape says what a press would do: a hand on a name, arrows on an edge, a cross on the ground.

While the hand moves, the screen shows the desk as the text would have it, and the text is written once, as the button comes up. So a drag that you bring back has changed nothing.

**A drag by a name carries what the name says**, a tab or the group itself, and on the tag of another group it goes in there. One by a blank of the tag moves the group and no more, so a group can lie over the tag of another too. Where a click means something, a drag begins two letters on, or a row, since a hand that clicks is not still (`cmd/wm/7-window/14-hand/09-carry.go`).

What the hand does the words of fr do too, for each is one edit of the text. ` , and ` g have you write the line itself, and it is read by the rule that reads the text.

## What it shows without a word

Each is a fact the window has already, drawn in a few pixels, and gone when it is no longer so. The blue underline is black in the light colours.

```
a blue line        around the group with the eye
a grey line        around the group before, the one that ` tab goes to; next
                   to none around any other
a white name       on grey, where you are: the tab with the eye on its tag, in
                   the bottom row its group. Every other name is soft
a red name         a tab where a command failed while your keys were elsewhere,
                   and a green one, where it ended well: till they go there or
                   the next command begins. So is the line around its group,
                   of two that say it the red one. Red and green go before
                   white and the grey line, and the blue line before them
a cyan name        under wm -m, a tab that rings: it asks for you, till your keys
                   go there. Red and green go before it
a dot by a name    the ed there holds text that is not saved, where it draws
                   by -s, as the view's does; for in a terminal is a screen
a grey line        between two tabs of one group
a bold name        a tab that shows, on grey on its tag; in the bottom row
                   a group that shows, with no grey
the bottom row     the desk's tag; or a line that ` , and ` g ask for; or what
                   is wrong with the text, till it is mended
grey dots          the ground, where no group is
a size             in the place of a group's name, while you drag its edge
a lit ground       under what you drag, which goes by the pixel: its place, in
                   whole letters, once you let go
a lit tag          of the group that takes the tab you drag
the cursor         an I-beam that blinks, where your keys go, unless the
                   program asked for another; elsewhere an outline
a blue underline   under the word you left clicked in a terminal, once it is
                   this, until the next key or click
a grey mark        at the right of a terminal that is scrolled back, where in
                   its rows you are; under the pointer it is a column wide,
                   to press or drag
a green mark       at the left of a row that just changed, for a second
your taskbar       lit, when a terminal rings its bell and you are in another
                   window
```

What a name can say is one table, a word and a colour a row (`cmd/wm/5-host/13-cues/04-cues.go`). The name and the line take the colour from it, by one rule for a tab, a group and the desk, and fr names the word. A shell says itself how a command ended, by OSC 133 (`doc/usage.md:/What a name says/`), and that is the one thing of these that the window keeps; the rest it reads off what runs.

A blink is a picture drawn twice a second, so it stops, lit, five blinks after the last key, and a window at rest draws nothing.
