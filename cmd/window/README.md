window: sys's views in a desktop window, beside the terminal, and the check that sys's programs need no terminal: fm, ed and the lens run here as they are, each at the end of a pipe (-s), and what is no text is laid out by lib/view, the terminal's own view, whose lines this draws as runs (`lib/view/5-screen/04-lines.go:/Lines is the screen/`). A frame's shell runs in a terminal of the window's own, st's as lib/vt has it, on a pty, and each program has one behind its view, its console, for what it runs.

```
fr -w [thing]         fr's frame, opened at thing: handed to
                      the window running, else a new one on its
                      folder, as `fr slots` lays it out; outside
                      tmux a bare fr is the same
fr -w -l [thing]      the same, a new window light, in acme's
                      colours, its programs with it
                      (`lib/palette/1-palettes/03-light.go`); dark without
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
            its tabs, its screen as strips
5-host      the frame's slots, a program in each, on its console
6-mouse     the three buttons and the wheel, as on the terminal
7-window    the window: input, drawing and the frame, on lib/win,
            which is all it knows of the desktop
```

How to use it is `doc/usage.md`, and why it looks and acts so, `doc/design/fr.md` and `doc/design/mouse.md`. What fm runs, fzy for its finders say, runs on fm's console, which comes to the front of fm's slot while it writes there (`doc/design/view.md:/The console/`).

Closing the window ends what runs in it. What ed has not saved is then in gone (`doc/design/state.md`).
