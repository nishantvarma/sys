# ol: the thing at cur, seen its ways

**A lens shows a thing one way, and ol is the viewer that has them all.** What it shows is made from the thing and never typed in. On a desk the lenses are tabs of one group, beside ed:

```
edit       the text as written, the one name typed in, which is ed
read       its parts, as rows that fold
diff       what git holds changed: untracked, unstaged, unmerged, staged, and
           the commits not pushed yet; on a commit, what it changed
hist       its commits, a row each, with a graph on a repository
info       its kind, and what can be done to it
```

How to use each, and how to have it as text, is in `doc/usage.md:/## The views/`. The keys that all views read by are in `doc/design/keys.md`, and how a row looks is the view's (`doc/design/view.md`).

Three things hold for each lens:

- It reads the thing, never another lens, so one taken away breaks no other.
- It follows cur while it is in sight, unless it was given a thing: then it stays.
- A move to a row that names a place says it to cur, and ed goes to that line. A commit names none, nor does a hunk's head. On a folder no move says anything, for there fm is the one that picks (`cmd/ol/8-run/13-reach.go`).

Read shows the text as ed holds it, unsaved lines too (`cmd/ed/README.md:/## What is kept/`). The diff and hist are git's, and show what is saved.

## The reader, by kind

What read shows is the tree that a reader makes, picked by the thing's kind as o picks an opener. A new kind is a new line in one table (`cmd/ol/4-read/02-readers.go`), and its reader goes in `lib/lang`.

```
a note      its parts, by the marks its writer made
Go          its declarations
Python      its classes and functions
a list      marks or these, a row an address, and a move on it goes there
the rest    its lines, by their indent, blank lines kept
a folder    its README's parts, then each entry, with a file's quick parts
```

A folder is read a level at a time, to a megabyte, so where it runs out every level above is whole. What git ignores is left out, and so is a name that starts with a dot.

## A chart in a note

A flowchart in a code block that says mermaid is drawn where it stands, in runes (`lib/pic`). Mermaid is the one notation, for others draw it too, and the text stays readable where nothing does.

- The drawing is text itself, so no view knows of charts: it folds, scrolls and is clicked as a code is, and a click goes to the block.
- What is drawn is what most charts are: TD or LR, boxes in any of the usual marks, --> and ---, and a word on an arrow. All boxes look alike, and a line that says only a colour is left out.
- A block with any other line is shown as it is written, whole, for half a chart would say something else.

## Read, never typed: the act rule

A view never types text, so no key changes a text out of sight. Each key of a view, fm's too, does one of three things:

```
reads       a move, a fold, a search: every view's
hands on    gives the row to a verb: enter opens it, e edits it, a middle
            click puts it, or the word clicked, at the shell's prompt
acts        does it there and keeps the cursor on the result: fm's file acts,
            the diff's s, u and X
```

A key that takes a thing asks first, on the bottom line, and only y does it. What an act would take is lit before you press (`cmd/ol/5-git/2-diff/13-scope.go`). What needs a terminal, a commit's message or a hunk in an editor, runs in one, on a desk a tab where the terminals are.

## The diff: what each key changes

The diff is magit's status in a lens. A change goes from unstaged to staged to unpushed, and u is a step back from either.

```
s u      git's index alone, by the hunk, the file or the section. Your files
         stay as they are
u        on the newest commit, while it is not pushed: the commit goes, and
         its changes are staged again. A merge and the first commit stay
E        the index: it stages the hunk as you leave it in your editor, and
         the file keeps its own lines. What git does not take is kept, and
         the terminal says where
X        your files: an unstaged change goes, or an untracked file. What the
         file held is in gone first
C A P    the commits and the branch, by git, in a terminal
```

X takes only what was on the screen: what changed on disk since is refused (`cmd/ol/5-git/2-diff/18-still.go`). It does not ask whether ed holds the file unsaved, as the word X does, but ed keeps its text.

With nothing changed the diff holds the last three commits, so that A amends the one just pushed and enter shows it. A commit is a row, there and in hist, and enter runs git show on it, so no patch is read before it is wanted.

## What it costs

- The diff is seven short reads of git, at each change but a move: 0.14 s with some 8000 lines changed. A move marks the cursor, in 1 ms. An untracked file is named and not read.
- Hist reads git's top, its branches and the newest 300 commits in 0.02 s, where reading their patches took 0.12.
- A folder is read again only when something in it is newer than its tree. A Python file in it is named and not read, for its reader is a program, 35 ms a file.
