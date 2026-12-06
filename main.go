// sparkd is the first userspace program executed after kernel boot on
// the bare-kernel usersystem. It:
//
//  1. Mounts all required kernel filesystems (/proc, /sys, /dev, /tmp, …)
//  2. Reads and starts every enabled background service from /etc/sparkd/
//  3. Launches gosh (the interactive shell) in the foreground
//  4. When gosh exits, signals all background services to stop and exits
//
// sparkd is intentionally minimal: no cgroups, no socket activation,
// no dependency management — just process supervision for a hand-rolled
// user-land system.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"sparkd/fs"
	"sparkd/shell"
	"sparkd/supervisor"
	"sparkd/unit"
	"syscall"
)

func main() {
	// --- Phase 0: mount kernel filesystems ---
	// Must run before any service or shell that depends on /proc, /sys,
	// /dev, or /tmp.
	fs.MountAll()

	// --- Phase 0.5: bring up the network interface via udhcpc ---
	// udhcpc requests a DHCP lease on the primary interface and applies
	// it via /usr/share/udhcpc/default.script (run with udhcpc's env
	// vars set: $ip, $subnet, $router, $dns, $interface).
	// The interface name can be overridden with the SPARKD_IFACE
	// environment variable (default "eth0"). Failure is non-fatal:
	// the system still boots, the user can configure the network
	// manually later.
	iface := os.Getenv("SPARKD_IFACE")
	if iface == "" {
		iface = "eth0"
	}
	// udhcpc may live in /usr/sbin, /sbin, /bin, or /usr/bin depending
	// on the rootfs layout. Probe them in order before running.
	var udhcpcPath string
	for _, p := range []string{"/usr/sbin/udhcpc", "/sbin/udhcpc", "/bin/udhcpc", "/usr/bin/udhcpc"} {
		if _, err := os.Stat(p); err == nil {
			udhcpcPath = p
			break
		}
	}
	if udhcpcPath == "" {
		fmt.Println("sparkd: udhcpc not found, skipping network setup")
	} else {
		udhcpc := exec.Command(udhcpcPath, "-i", iface,
			"-s", "/usr/share/udhcpc/default.script")
		udhcpc.Stdout = os.Stdout
		udhcpc.Stderr = os.Stderr
		if err := udhcpc.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "sparkd: udhcpc (%s): %v (continuing)\n", iface, err)
		} else {
			fmt.Printf("sparkd: udhcpc (%s) ok\n", iface)
		}
	}

	// --- Phase 1: background services ---
	// An installed /etc/sparkd/gone-desktop.service wins; otherwise the
	// desktop is auto-loaded from a known binary location so a fresh
	// rootfs boots straight into the graphical session.
	svcs := ensureDesktop(unit.Load())
	if len(svcs) == 0 {
		fmt.Println("sparkd: no enabled services in " + unit.Dir)
	} else {
		fmt.Printf("sparkd: starting %d service(s)\n", len(svcs))
	}
	sup := supervisor.New(svcs)

	// --- Phase 2: interactive console (foreground) ---
	// gosh owns the TTY. A SIGINT/SIGTERM to sparkd is forwarded to
	// gosh's process group so Ctrl-C reaches the shell too.
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		// Let gosh handle it; sparkd exits when gosh exits.
		fmt.Fprintf(os.Stderr, "\nsparkd: got signal, stopping services\n")
		sup.Stop()
		os.Exit(0)
	}()

	if err := shell.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "sparkd: shell exited with error: %v\n", err)
	}

	// --- Phase 3: clean shutdown ---
	sup.Stop()
	fmt.Println("sparkd: all services stopped, exiting")
}
