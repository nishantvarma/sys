//go:build linux

package vt_test

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/vt"
)

// A program on a pty sees st's TERM and its size, and draws a screen.
func TestStart(t *testing.T) {
	cmd := exec.Command("sh", "-c",
		`printf '%s %s;' "$TERM" "$(stty size)"; read x; stty size`)
	pty, err := vt.Start(cmd, 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	defer pty.Close()
	buf := make([]byte, 64)
	n, _ := pty.Read(buf)
	if got, want := string(buf[:n]), "st-256color 24 80;"; got != want {
		t.Errorf("started 80 by 24: %q, want %q", got, want)
	}
	if err := vt.Setsize(pty, 100, 30); err != nil {
		t.Fatal(err)
	}
	pty.Write([]byte(NL))
	out, _ := io.ReadAll(pty) // to the pty's end, EIO, once it exits
	cmd.Wait()
	if got, want := string(out), printed("", "30 100", ""); got != want {
		t.Errorf("told 100 by 30, then Return: %q, want %q", got, want)
	}
	tm := vt.New(20, 3, io.Discard)
	tm.Write(out)
	got, want := shown(tm), []string{"", "30 100", ""}
	if !slices.Equal(got, want) {
		t.Errorf("the screen: %q, want %q", got, want)
	}
}

// The pty is what a program leaves unset, and its terminal; it needs one.
func TestPiped(t *testing.T) {
	var out strings.Builder
	cmd := exec.Command("sh", "-c",
		`read x; echo "$x"; echo on the tty >/dev/tty; echo err >&2`)
	cmd.Stdin, cmd.Stdout = strings.NewReader("piped"+NL), &out
	pty, err := vt.Start(cmd, 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	defer pty.Close()
	screen, _ := io.ReadAll(pty) // to the pty's end, EIO, once it exits
	cmd.Wait()
	if got, want := out.String(), "piped"+NL; got != want {
		t.Errorf("the pipe: %q, want %q", got, want)
	}
	got, want := string(screen), printed("on the tty", "err", "")
	if got != want {
		t.Errorf("the pty: %q, want %q", got, want)
	}
	all := exec.Command("true")
	all.Stdin, all.Stdout, all.Stderr = os.Stdin, os.Stdout, os.Stderr
	_, err = vt.Start(all, 80, 24)
	want = "vt: cmd leaves the pty no descriptor"
	if fmt.Sprint(err) != want {
		t.Errorf("all three set: %v, want %s", err, want)
	}
}

// A pty's foreground is the program it runs, which is told its folder.
func TestForeground(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("sh", "-c", `echo "$PWD"; read x`)
	cmd.Dir = dir
	pty, err := vt.Start(cmd, 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		pty.Close()
		cmd.Wait()
	}()
	if g, err := vt.Foreground(pty); err != nil || g != cmd.Process.Pid {
		t.Errorf("the foreground: %d, %v, want the program's, %d", g,
			err, cmd.Process.Pid)
	}
	buf := make([]byte, 256)
	n, _ := pty.Read(buf) // the line's end may come in a read of its own
	if got := strings.TrimRight(string(buf[:n]), CRLF); got != dir {
		t.Errorf("PWD: %q, want %q", got, dir)
	}
}
