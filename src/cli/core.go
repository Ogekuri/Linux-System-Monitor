// Package cli provides the shared command dispatcher for both executable names.
package cli

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/service"
)

// Version is the application release reported by both commands.
// @brief Identify the installed release.
// @details Updated together with script headers and README by galias.
// @satisfies DES-072 REQ-002 REQ-012
const Version = "0.2.0"

const (
	program    = "systemmonitor"
	shortName  = "sysmon"
	repository = "Ogekuri/Linux-System-Monitor"
	module     = "github.com/" + repository
)

type application struct {
	home, platform string
	now            time.Time
	client         *http.Client
	run            func(*exec.Cmd) error
	out, stderr    io.Writer
}

// Run executes one invocation and returns its process exit status.
// @brief Process a single CLI invocation.
// @details Scans arguments in linear time and accesses the user's configuration and version cache.
// @param args Command arguments excluding the executable.
// @param out Destination for responses and notifications.
// @param stderr Destination for diagnostics.
// @return Zero for success, one for CLI failures, 75 for service hard restart, or the installer exit status.
// @satisfies PRJ-003 PRJ-004 PRJ-005 PRJ-006 PRJ-010 DES-003 DES-004 CTN-005 CTN-006 REQ-048 REQ-060
func Run(args []string, out, stderr io.Writer) int {
	home, err := os.UserHomeDir()
	if err != nil {
		if account, e := user.Current(); e == nil {
			home = account.HomeDir
		}
	}
	app := application{
		home: home, platform: runtime.GOOS, now: time.Now(),
		client: &http.Client{Timeout: 2 * time.Second},
		run:    (*exec.Cmd).Run, out: out, stderr: stderr,
	}
	return app.dispatch(args)
}

// @brief Apply version gating and command precedence.
// @satisfies REQ-001 REQ-002 REQ-007 REQ-034 REQ-038 REQ-043 REQ-045 REQ-060
func (a application) dispatch(args []string) int {
	has := func(flag string) bool { return slices.Contains(args, flag) }
	path := filepath.Join(a.home, ".config", program, "config.json")
	report := has("--ver") || has("--version")
	serveMode := has("--serve") && !report && !has("--help")
	if !serveMode && (report || !checkDisabled(path)) {
		if err := a.checkVersions(report); err != nil {
			return a.fail(err)
		}
	}
	if report {
		return 0
	}
	if serveMode {
		return a.serve(path)
	}
	if !has("--help") {
		switch {
		case has("--upgrade"):
			return a.upgrade(has("--develop") || has("--dev"), has("--force"))
		case has("--uninstall"):
			return a.uninstall()
		}
		for _, flag := range []string{"--get", "--set", "--unset", "--print-raw", "--print", "--info"} {
			if i := slices.Index(args, flag); i >= 0 {
				if a.home == "" {
					return a.fail(fmt.Errorf("cannot resolve the home directory: $HOME is unset"))
				}
				if err := configure(path, flag, args[i+1:], a.out); err != nil {
					return a.fail(err)
				}
				return 0
			}
		}
	}
	if _, err := fmt.Fprint(a.out, help); err != nil {
		return a.fail(err)
	}
	return 0
}

// @brief Load configuration and run the supervised service runtime.
// @satisfies PRJ-010 REQ-007 REQ-060 REQ-064
func (a application) serve(configPath string) int {
	if a.home == "" {
		return a.fail(fmt.Errorf("cannot resolve the home directory: $HOME is unset"))
	}
	loadCfg := func() (service.Config, error) {
		return LoadServiceConfig(configPath, a.home, os.Getenv("XDG_RUNTIME_DIR"))
	}
	cfg, err := loadCfg()
	if err != nil {
		return a.fail(err)
	}
	sup := service.NewSupervisor(service.Options{
		Program:    program,
		Version:    Version,
		Config:     cfg,
		LoadConfig: loadCfg,
		Stdout:     a.out,
		Stderr:     a.stderr,
	})
	return sup.Run()
}

// @brief Write a diagnostic and return failure.
// @satisfies REQ-023
func (a application) fail(err error) int {
	fmt.Fprintln(a.stderr, "Error:", err)
	return 1
}
