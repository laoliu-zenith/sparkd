// Package unit reads and validates sparkd unit files.
//
// A unit file is a plain-text key=value file placed in /etc/sparkd/
// with a .service suffix. Lines starting with # are comments; blank
// lines are ignored.
//
// Recognised keys:
//
//	name=<service-name>
//	cmd=<executable-path>
//	args=<space-separated-arguments>
//	enable=true|false    (default false)
//	restart=true|false   (default false)
//
// Only services with enable=true and a non-empty cmd are returned.
package unit

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Dir is where sparkd looks for unit files.
const Dir = "/etc/sparkd"

// Service is one parsed unit.
type Service struct {
	Name    string
	Cmd     string
	Args    []string
	Enable  bool
	Restart bool
}

// Parse reads a single .service file and returns the Service it defines.
func Parse(path string) (Service, error) {
	f, err := os.Open(path)
	if err != nil {
		return Service{}, err
	}
	defer f.Close()

	var s Service
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch key {
		case "name":
			s.Name = val
		case "cmd":
			s.Cmd = val
		case "args":
			s.Args = strings.Fields(val)
		case "enable":
			s.Enable = val == "true"
		case "restart":
			s.Restart = val == "true"
		}
	}
	return s, scanner.Err()
}

// Load walks Dir and returns every enabled, runnable service.
// It logs a warning and skips files that fail to parse.
func Load() []Service {
	entries, err := os.ReadDir(Dir)
	if err != nil {
		// On a bare-kernel system /etc/sparkd may not exist yet.
		// Treat that as "no services" rather than an error.
		if os.IsNotExist(err) {
			return nil
		}
		fmt.Fprintf(os.Stderr, "sparkd: cannot read %s: %v\n", Dir, err)
		os.Exit(1)
	}

	var out []Service
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".service") {
			continue
		}
		s, err := Parse(filepath.Join(Dir, e.Name()))
		if err != nil {
			fmt.Fprintf(os.Stderr, "sparkd: parse %s: %v\n", e.Name(), err)
			continue
		}
		if !s.Enable || s.Cmd == "" {
			continue
		}
		if s.Name == "" {
			s.Name = strings.TrimSuffix(e.Name(), ".service")
		}
		out = append(out, s)
	}
	return out
}
