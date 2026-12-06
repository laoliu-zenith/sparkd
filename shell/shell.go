// Package shell runs the interactive gosh console as the foreground
// process. It inherits stdin/stdout/stderr from sparkd and signals
// shutdown when the user exits.
package shell

import (
	"fmt"
	"os"
	"os/exec"
)

// Path is the gosh binary location. Override at build time:
//
//	-ldflags "-X sparkd/shell.Path=/usr/local/bin/gosh"
var Path = "/bin/gosh"

// Run starts gosh and blocks until it exits. It returns any error
// from launching the binary itself.
func Run() error {
	cmd := exec.Command(Path)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return err
	}
	fmt.Printf("sparkd: gosh started pid=%d\n", cmd.Process.Pid)

	// Wait blocks until gosh exits (user typed exit or Ctrl-D).
	err := cmd.Wait()
	return err
}
