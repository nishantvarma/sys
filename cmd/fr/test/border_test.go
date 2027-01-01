package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"sys/lib/vt"
)

// TestBorder: a click on a name in the border over a pane is a press on that
// name, as tmux/conf has it, and what fr will not do is said on tmux's message
// line.
func TestBorder(t *testing.T) {
	needs(t, "tmux", "rc")
	// the server's programs run this tmux, as the test does: another on
	// /usr/bin speaks another version of tmux's protocol; and no sys
	// script is on their path, so no hook moves a pointer
	bin := t.TempDir()
	for _, p := range []string{"tmux", "rc"} {
		at, _ := exec.LookPath(p)
		os.Symlink(at, filepath.Join(bin, p))
	}
	copied(t, bin, "fm=stand", "ed=stand", "ol=stand")
	h := hosted(t, "TERM=xterm-256color", "PATH="+filepath.Dir(fr)+":"+
		bin+":/usr/bin:/bin")
	if out, err := h.ask("bind", "-n", "MouseUp1Control0",
		"select-pane"); err != nil {
		t.Skipf("tmux has no control ranges: %s", out)
	}
	conf, err := filepath.Abs("../../../tmux/conf")
	if err != nil {
		t.Fatal(err)
	}
	h.tm("source-file", conf)
	h.tm("set", "-g", "mouse", "on")
	h.tm("set", "-g", "display-time", "3000")

	// the client is on a terminal of the test's own, whose screen is what
	// tmux drew there
	client := exec.Command("tmux", "attach", "-t", "main")
	client.Env = append(h.env, "TMUX=")
	pty, err := vt.Start(client, 200, 50)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pty.Close()
		client.Process.Kill()
		client.Wait()
	})
	var mu sync.Mutex
	screen := vt.New(200, 50, pty)
	go func() {
		for b := make([]byte, 4096); ; {
			n, err := pty.Read(b)
			mu.Lock()
			screen.Write(b[:n])
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	// drawn is a row of the screen from column x on
	drawn := func(x, y int) (row string) {
		mu.Lock()
		defer mu.Unlock()
		for _, c := range screen.Line(y)[x:] {
			row += string(c.Rune)
		}
		return row
	}
	click := func(name, word string) func() {
		return func() {
			x, y := 0, 0
			fmt.Sscan(h.tm("display", "-p", "-t", h.pane(name),
				"#{pane_left} #{pane_top}"), &x, &y)
			row, _, ok := strings.Cut(drawn(x, y-1), " "+word+" ")
			if !ok {
				t.Fatalf("no %s over %s: %s", word, name, row)
			}
			x += len([]rune(row)) + 2
			fmt.Fprintf(pty, "\x1b[<0;%d;%dM", x, y)
			time.Sleep(50 * time.Millisecond)
			fmt.Fprintf(pty, "\x1b[<0;%d;%dm", x, y)
		}
	}
	// now is the desk, and what the message line says
	now := func() string {
		said := strings.TrimSpace(drawn(0, 49))
		if !strings.HasPrefix(said, "fr: ") {
			said = ""
		}
		return h.held() + said
	}
	fm, read, alone := "* "+fmCard, "> "+view("read"), text(
		"> "+view("read"), "- shell/1", "- view/edit")
	walk(t, now, []step{
		{func() { h.open(work) }, laid},
		{click("view/edit", "read"), text(fm, read, "* "+shell,
			"- view/edit")},
		{click("shell/1", "–"), text(fm) + alone},
		{click("view/read", "⛶"), text(fm) + strings.Replace(alone,
			`] "`, `] zoomed "`, 1)},
		{click("view/read", "⛶"), text(fm) + alone},
		{click("fm", "×"), alone},
		{click("view/read", "–"), alone +
			"fr: nothing would be left to see"},
	})
}
