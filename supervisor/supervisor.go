// Package supervisor manages the lifecycle of background services:
// start, wait, restart-on-exit, and clean shutdown.
package supervisor

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"sparkd/unit"
)

// Supervisor runs a set of services and shuts them down on demand.
type Supervisor struct {
	services []unit.Service
	wg       sync.WaitGroup
	stop     chan struct{}
}

// New creates a Supervisor and starts every service in svcs.
// The services run in background goroutines; call Stop when the
// foreground console (gosh) exits.
func New(svcs []unit.Service) *Supervisor {
	s := &Supervisor{
		services: svcs,
		stop:     make(chan struct{}),
	}
	for _, svc := range svcs {
		s.wg.Add(1)
		go s.supervise(svc)
	}
	return s
}

// Stop signals all services to stop and waits for them to exit.
func (s *Supervisor) Stop() {
	close(s.stop)
	s.wg.Wait()
}

// supervise runs the restart loop for a single service.
func (s *Supervisor) supervise(svc unit.Service) {
	defer s.wg.Done()
	for {
		cmd, err := start(svc)
		if err != nil {
			fmt.Fprintf(os.Stderr, "sparkd: start %s: %v\n", svc.Name, err)
			if !svc.Restart {
				return
			}
			select {
			case <-s.stop:
				return
			case <-time.After(500 * time.Millisecond):
			}
			continue
		}
		fmt.Printf("sparkd: started %s pid=%d\n", svc.Name, cmd.Process.Pid)

		// Wait on a goroutine so a shutdown request can interrupt a
		// long-running service (such as the desktop session).
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()

		select {
		case <-s.stop:
			_ = cmd.Process.Signal(syscall.SIGTERM)
			<-done
			return
		case err = <-done:
		}

		fmt.Fprintf(os.Stderr, "sparkd: %s exited (err=%v)\n", svc.Name, err)
		if !svc.Restart {
			return
		}
	}
}

// start launches svc.Cmd with the given args and attaches stdout/stderr.
func start(svc unit.Service) (*exec.Cmd, error) {
	cmd := exec.Command(svc.Cmd, svc.Args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}
