# lens: the thing at cur, seen its ways

**A lens shows a thing one way.** It is made from the thing and never typed in, and ol shows it. In a frame the lenses are tabs of one slot, beside ed:

```
edit       the text as written, the one tab typed in, which is ed
render     its parts, as rows that fold
diff       what git holds changed: untracked, unstaged, unmerged, staged, and
           the commits not pushed yet; on a commit, what it changed
history    its commits, a row each, with a graph on a repository
inspect    its kind, and what can be done to it
```

Three things hold for each:

- It reads the thing, never another lens, so one taken away breaks no other.
- It follows cur while it is in sight, unless it was given a thing: then it stays. The render shows the text as ed holds it, unsaved lines too, for in a frame ed puts that in a file after each burst of keys (`cmd/ed/7-loop/14-share.go`); the diff and the history show what is saved. ed says nothing of a text's structure, so it stays an editor.
- A move to a row that names a place says it to cur, and ed goes to that line. A commit names none, nor does a hunk's head. On a folder no move says anything, for there fm is the one that picks (`cmd/ol/8-run/13-reach.go:/But not on a folder/`).

## The reader, by kind

The render is the tree that a reader makes, picked by the thing's kind as o picks an opener (`cmd/ol/4-render/02-readers.go:/var readers/`). A new kind is a new line there, and its reader goes in `lib/format`.

```
a note      its parts, by the marks its writer made
Go          its declarations
Python      its classes and functions
a list      marks or these, a row an address, and a move on it goes there
the rest    its lines, by their indent, blank lines kept
a folder    its README's parts, then each entry, with a file's quick parts
```

A folder is read a level at a time, to a megabyte, so where it runs out every level above is whole (`cmd/ol/4-render/05-listed`). What git ignores is left out, and so is a name that starts with a dot.

ol -p render README.md prints that tree as text, a part a line, its address first, as grep prints a hit, so that a verb takes the row (`doc/design/language.md:/A list is lines/`), for any other tool (`cmd/ol/8-run/03-print.go`).

## A chart in a note

A flowchart in a code block that says mermaid is drawn where it stands, in runes, as GitHub draws it on a page (`lib/picture`):

```mermaid
flowchart LR
  you -- point --> cur
  cur --> fm
  cur --> ed
  cur --> ol
```

- Mermaid is the one notation, for others draw it too, and the text stays readable where nothing does.
- The drawing takes the place of the block's text and is text itself, so no view knows of charts: it folds, scrolls and is clicked as a code is, and a click goes to the block.
- What is drawn is what most charts are: TD or LR, boxes in any of the usual marks, --> and ---, and a word on an arrow. All boxes look alike, and a line that says only a colour is left out.
- A block with any other line is shown as it is written, whole, for half a chart would say something else.

## Read, never typed: the act rule

A view never types text, so no key changes a text out of sight. Each key of a view does one of three things:

```
reads       a move, a fold, a search: every view's
            (`doc/design/keys.md:/One set for reading/`)
hands on    gives the row to a verb: enter opens it, e edits it, a middle
            click puts it at the shell's prompt
acts        does it there and keeps the cursor on the result: fm's file acts,
            the diff's s, u and X
```

A key that takes a thing asks first, on the bottom line, and only y does it (`lib/outline/1-node/08-sure.go:/func Sure/`). What an act would take is lit before you press (`cmd/ol/5-git/2-diff/13-scope.go`). What needs a terminal, a commit's message or a hunk in an editor, runs in one, a tab of the panel in a frame.

## The diff, and the history

The diff is magit's status in a lens. s and u stage and unstage what the cursor is in, a hunk, a file or a section, and X discards it. A change goes from unstaged to staged to unpushed, and u is a step back from either, so it undoes the newest commit too, while it is not pushed (`cmd/ol/5-git/2-diff/15-staging/03-uncommitted.go`). C, A and P commit, amend and push, and E edits a hunk before staging it (`doc/usage.md:/### Diff/`). X takes only what was on the screen: a hunk that changed since is refused (`cmd/ol/5-git/2-diff/18-still.go`).

With nothing changed the diff holds the last three commits, so that A amends the one just pushed and enter shows it (`cmd/ol/5-git/2-diff/01-diffed/01-diffed.go:/commits(top, "-n"/`). They are rows, as unpushed ones are, and read no patch.

The history shows what the diff wrote. Its rows are commits, and enter runs git show on one, so no patch is read before it is wanted (`cmd/ol/5-git/3-history/05-shown.go`).

## What it costs

Measured on sys, in December 2026:

- the diff is seven short reads of git, at each change but a move: 0.14 s with some 8000 lines changed. A move marks the cursor, in 1 ms. An untracked file is named and not read.
- the history's reads of git, its top, its branches and the newest 300 commits, take 0.02 s, where reading their patches took 0.12
- a folder is read again only when something in it is newer than its tree (`cmd/ol/3-tree/10-stale.go`). A Python file in it is named and not read, for its reader is a program, 35 ms a file.
