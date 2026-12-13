state: undecided

# the list of tabs starts with their addresses

A list is lines, each starting with its address, so that grep picks from it and a verb takes what is left (`doc/design/language.md:/A list is lines/`). fr tab starts each line with a mark, and so it is the one list that no verb can read:

```
now    > panel %10 python3
so     %10: > panel python3

fr tab | grep python3 | X    closes what runs python3
```

It is one function, `lib/tabs/2-list/01-listed.go`, the one script that reads it, `sh/running`, and the rows that `lib/tabs/test`, `cmd/fr/test` and `cmd/window/test` hold it to.
