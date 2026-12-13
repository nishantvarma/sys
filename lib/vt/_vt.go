//go:build linux

// Package vt is a terminal as a host runs one, ported from st: what a
// program writes, its text and its escape sequences, becomes a screen of
// cells, and what the host is given, a key, a paste, the mouse, becomes
// what the program reads. Each function of st.c that reads the sequences
// has one here, by st's name less the t most of them begin with, and the
// keys send what st's key table, in config.h, has them send. The window,
// the drawing, the selection and the printer are the host's, or no one's.
// tty is the other side, a terminal as a program here sees one.
//
// A Term is st's term and the parts of its window that the program sets.
// It is used from one goroutine at a time, as st's one loop uses them.
package vt

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
	"golang.org/x/sys/unix"

	. "sys/lib/char"
)

<<others>>
