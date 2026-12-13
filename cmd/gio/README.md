gio: sys's views drawn by gio (gioui.org), a window beside the terminal, and the check that sys's programs need no terminal: fm, ed and the lens run here as they are, each at the end of a pipe (-s), and what is no text is laid out by sys/view, the terminal's own view, whose lines this draws as runs (`lib/view/5-screen/05-lines.go:/Lines is the screen/`). A frame's shell runs in a terminal of the window's own, st's as sys/vt has it, on a pty, and each program has one behind its view, its console, for what it runs.

```
cmd/gio/build         into bin/window
cmd/gio/build test    vet and tests, cmd/gio/test's, on the fm, ed and
                      fr in bin/
fr -w [thing]         fr's frame, opened at thing: handed to
                      the window running, else a new one on its
                      folder, as `fr slots` lays it out; outside
                      tmux a bare fr is the same
fr -w -l [thing]      the same, a new window light, in acme's
                      colours, its programs with it
                      (`lib/palette/1-palettes/03-light.go`); dark without
```

sys's ./build runs it, last, and goes first when it is run alone, for it is tangled by bin/tangle, as fm and ed are, and the tests and the window run the fm, ed and fr in bin/. Its own go module, so that sys takes on neither gio nor cgo; it needs freetype2, fontconfig, `DejaVuSansMono.ttf` and gio's C headers, which ./build names when they are missing.

## What is where, a folder a layer, a file a declaration

```
1-face      text by freetype, sharp as the terminal's
            and, for a rune DejaVu lacks, in the font
            fontconfig finds for it, as st falls back:
            a rune two columns wide that the face lacks,
            an emoji, in a colour font, its picture fit to
            two cells (fonts-noto-color-emoji), and any
            other rune, or an emoji no colour font holds,
            in an outline font, in the text's colour
            (fonts-symbola); a line or a block, ─ to ▟, is
            drawn to the cell's own edges, so it joins the
            next, as alacritty draws it, but for a dashed
            line or a diagonal, which are the font's
2-look      ed's text, and sys/view's lines, as strips
3-model     a program as the window holds it: sys/view for a
            folder or the lens, a text drawn here
4-term      a terminal, a shell's or a program's console: its pty,
            its tabs, its screen as strips
5-host      the frame's slots, a program in each, on its console
6-mouse     the three buttons and the wheel, as on the terminal
7-x11       the window on X11: the pointer, which xdotool moves,
            and full screen and a look at a bell, the window
            manager's, which wmctrl asks of it
8-window    the window: input, drawing and the frame; the one
            layer that knows gio, but for its X11 side
```

How to use it is `doc/usage.md`, and why it looks and acts so, `doc/design/fr.md` and `doc/design/mouse.md`. What fm runs, fzy for its finders say, runs on fm's console, which comes to the front of fm's slot while it writes there (`doc/design/view.md:/The console/`).

Closing the window ends what runs in it, and drops what ed has not saved.
