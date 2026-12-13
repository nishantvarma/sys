# todo: what you mean to do, as a tree, in the order you do it

**The plan is a folder tree**, so fm walks it, ed types it and ol shows it, and it needs no program of its own. It is there while something is still to do.

```
todo/
  01-app -> ../app       a project, whole: its own todo/ is the list
  02-taxes.md            one item
  03-move/               an item that grew
    README.md            its text
    01-boxes.md
    02-van.md

to do it is to walk it: depth first, in the order of the names
next is the first leaf that is not done, and not blocked
```

## The grammar

```
order     the NN- of a name, in its own list: 01 is done first; a file with
          no number is no item
name      the rest of it, and the path down from the top: move/boxes
state:    the first line of a leaf: not built, undecided or blocked
after:    the leaves of its own list that come before it
goes:     the design note that takes it once it is built
```

- A state is typed at rest, by the person who edits the leaf. A folder has none of its own, for its leaves say it.
- Undecided is for a person, at every level.
- What is built goes into its design note, as what is there and why. What is not there stays out, and so do how it came to be, what was wrong before and the list of its tests, or the notes grow with each change.
- The list holds only what is still to do. A leaf that is built, or that will not be, goes, and leaves no note of why not.

## Each list is closed

A list orders and names only its own entries, so it reads the same alone and linked into another. To do a thing first, make it 01 where it lives, and its list 01 in the list above. A pointer to it from the top is a second place for one item, and the two drift.

Lists join by a link and not by a scan. A scan finds every folder that has a todo, but it has no order, and the order is the plan.

## Where ideas come in

At the top, as a bare name, and they grow in place: a name, a line, a README, a folder, a folder with a list of its own. When it is work, it moves to its project, and a link stands in its place.
