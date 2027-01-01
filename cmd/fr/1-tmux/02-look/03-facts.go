// facts are what tmux says of a pane, as paneOf reads it.
var facts = strings.Join([]string{"#{pane_id}", "#{pane_pid}", "#{@name}",
	"#{@before}", "#{pane_current_command}", "#{pane_current_path}",
	"#{pane_active}", "#{pane_last}", "#{pane_dead}",
	"#{cursor_x}#{cursor_y}", "#{alternate_on}", "#{window_id}"}, TAB)
