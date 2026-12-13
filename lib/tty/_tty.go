// Package tty is the terminal layer the sys programs share: raw mode,
// buffered output, keys and clicks decoded, line input, and the escape
// codes and colours every program paints with.
package tty

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
	"golang.org/x/sys/unix"
	"golang.org/x/term"

	. "sys/lib/char"
)

<<others>>
