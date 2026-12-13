// losing holds ed's end till what is unsaved is in gone, for a hang-up also
// ends the loop, and the two come together.
var losing sync.Mutex
