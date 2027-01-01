state: not built

# quit a floating window

q in ed or ol on a desk goes back to fm, and the program stays (`cmd/ed/6-commands/06-file/03-quit.go:/func/`, `cmd/ol/7-keys/18-quit.go:/func/`). That is right only in a tiled window, which has a fixed place in the frame. A floating window is independent: there q ends the program, as with no fm, and ed still asks about unsaved changes first.
