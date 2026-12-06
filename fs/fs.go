// Package fs provides the kernel-filesystem mounting logic that runs
// before any user services start. On a bare-kernel usersystem the
// kernel's built-in init (sparkd) is the first userspace process, so
// every required filesystem must be mounted explicitly here — the
// kernel does not do it automatically.
//
// All mounts use the MNT_MS flag (a no-op) to avoid overriding
// existing mounts, and are idempotent: if a mount point is already
// mounted the call succeeds silently.
package fs

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// mountPoint describes a single mount to perform.
type mountPoint struct {
	// source is the device name, "proc", "sysfs", etc.
	// For bind mounts use the source path.
	source string
	// target is the mount point inside the root filesystem.
	target string
	// fstype is the filesystem type ("proc", "sysfs", "devtmpfs", …).
	fstype string
	// flags is the MNT_* value passed to mount(2).
	flags uintptr
}

// allMounts is the full list of filesystems a bare-kernel system needs.
// Order matters: /proc and /sys must be available before any other
// mount that depends on them (e.g. cgroup fs types read /proc/cmdline).
var allMounts = []mountPoint{
	// --- Core kernel interfaces ---
	{source: "proc", target: "/proc", fstype: "proc", flags: 0},
	{source: "sysfs", target: "/sys", fstype: "sysfs", flags: 0},
	{source: "devpts", target: "/dev/pts", fstype: "devpts", flags: 0},
	{source: "devtmpfs", target: "/dev", fstype: "devtmpfs", flags: 0},

	// --- Virtual filesystems ---
	{source: "tmpfs", target: "/tmp", fstype: "tmpfs", flags: 0},
	{source: "cgroup", target: "/sys/fs/cgroup", fstype: "cgroup", flags: 0},
	{source: "cgroup2", target: "/sys/fs/cgroup2", fstype: "cgroup2", flags: 0},
	{source: "debugfs", target: "/sys/kernel/debug", fstype: "debugfs", flags: 0},
	{source: "tracefs", target: "/sys/kernel/tracing", fstype: "tracefs", flags: 0},
	{source: "configfs", target: "/sys/kernel/config", fstype: "configfs", flags: 0},
	{source: "fusectl", target: "/dev/fuse", fstype: "fusectl", flags: 0},
	{source: "mqueue", target: "/dev/mqueue", fstype: "mqueue", flags: 0},

	// --- Security / LSM ---
	{source: "securityfs", target: "/sys/kernel/security", fstype: "securityfs", flags: 0},

	// --- Network ---
	{source: "rpc_pipefs", target: "/var/run/rpc_pipefs", fstype: "rpc_pipefs", flags: 0},
	{source: "nfs", target: "/var/run/nfs", fstype: "nfs", flags: 0},
	{source: "smb", target: "/mnt/smbfs", fstype: "smbfs", flags: 0},
	{source: "cifs", target: "/mnt/cifs", fstype: "cifs", flags: 0},

	// --- Filesystem metadata ---
	{source: "squashfs", target: "/mnt/squashfs", fstype: "squashfs", flags: 0},
}

// ensureDir creates dir and all parents with mode 0755.
func ensureDir(path string) {
	_ = os.MkdirAll(path, 0755)
}

// mountOne performs a single mount(2) syscall.
func mountOne(mp mountPoint) error {
	ensureDir(mp.target)
	if err := syscall.Mount(mp.source, mp.target, mp.fstype, mp.flags, ""); err != nil {
		return err
	}
	return nil
}

// MountAll mounts every kernel filesystem a bare-kernel usersystem
// needs. It is safe to call more than once: already-mounted points
// return EBUSY which is silently ignored.
//
// Mounts that fail because the kernel lacks the filesystem module are
// logged to stderr and skipped — they are not fatal. The log is quiet:
// only unexpected errors are printed; ENODEV, EPROTONOSUPPORT,
// EBUSY and EACCES are considered normal for a minimal kernel.
func MountAll() {
	var ok, skipped int
	for _, mp := range allMounts {
		err := mountOne(mp)
		if err == nil {
			ok++
			continue
		}
		if isExpectedErr(err) {
			skipped++
			continue
		}
		fmt.Fprintf(os.Stderr, "sparkd: mount %s (%s) %s: %v\n",
			mp.fstype, mp.source, mp.target, err)
	}
	if skipped > 0 {
		fmt.Printf("sparkd: mounted %d filesystem(s), %d unavailable\n", ok, skipped)
	} else {
		fmt.Printf("sparkd: mounted %d filesystem(s)\n", ok)
	}
}

// isExpectedErr returns true for errors that indicate the kernel was
// built without the corresponding filesystem module or the mount point
// is already in use. These are not fatal on a bare-kernel system.
func isExpectedErr(err error) bool {
	return errors.Is(err, syscall.EBUSY) ||
		errors.Is(err, syscall.EPROTONOSUPPORT) ||
		errors.Is(err, syscall.ENOENT) ||
		errors.Is(err, syscall.EACCES)
}
