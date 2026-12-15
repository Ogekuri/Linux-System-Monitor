package cli

import (
	"debug/buildinfo"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// @satisfies REQ-001 REQ-039
const help = `Usage: systemmonitor [command] [options] (` + Version + `)

Service Commands:
  --serve     - Run systemmonitor as a supervised background service with HTTP and REST servers.

Management Commands:
  --upgrade   - Reinstall systemmonitor on Linux; print manual command elsewhere.
  --uninstall - Uninstall systemmonitor on Linux; print manual command elsewhere.
  --ver       - Print the systemmonitor version.
  --version   - Print the systemmonitor version.
  --help      - Print the full help screen.

Configuration Commands:
  --get       - Print the value at Path as one JSON document.
  --set       - Parse Value into the schema type and persist it at Path.
  --unset     - Restore Path to its schema default and persist atomically.
  --print     - Print current values as a box-drawing tree, whole schema or at Path.
  --info      - Print parameter documentation with defaults, constraints, and examples.
  --print-raw - Print the exact bytes of the configuration JSON file.

Options:
  --dev       - With --upgrade: install from the GitHub development source (alias of --develop).
  --develop   - With --upgrade: install from the GitHub development source.
  --force     - With --upgrade: force full re-download and reinstallation.
`

// @brief Print non-Linux installation or removal instructions.
// @satisfies REQ-004 REQ-006 REQ-033
func (a application) manual(flag, command string) int {
	_, err := fmt.Fprintf(a.out, "WARNING: %s executes automatically on Linux only.\nRun manually: %s\n", flag, command)
	if err != nil {
		return a.fail(err)
	}
	return 0
}

const proxy = "https://proxy.golang.org"

// Both packages must be resolved from the same revision in one go install.
// @brief Install both executable names from one revision.
// @satisfies REQ-003 REQ-004 REQ-032 REQ-033 REQ-035 REQ-036 REQ-037 CTN-009 DES-005
func (a application) upgrade(develop, force bool) int {
	source, revision := proxy, "@latest"
	if develop {
		source, revision = "direct", "@develop"
	}
	args := []string{"install"}
	if force {
		args = append(args, "-a", "-modcacherw")
	}
	args = append(args, module+"/cmd/"+program+revision, module+"/cmd/"+shortName+revision)
	if a.platform != "linux" {
		env := "GOPROXY=" + source + " "
		if force {
			env += `GOMODCACHE="$(mktemp -d)" `
		}
		return a.manual("--upgrade", env+"go "+strings.Join(args, " "))
	}
	cmd := exec.Command("go", args...)
	cmd.Stdout, cmd.Stderr, cmd.Stdin = a.out, a.stderr, os.Stdin
	cmd.Env = append(os.Environ(), "GOPROXY="+source)
	if force {
		// Avoid clearing any user caches when requesting a fresh download.
		cache, err := os.MkdirTemp("", "go-force-*")
		if err != nil {
			return a.fail(err)
		}
		defer os.RemoveAll(cache)
		cmd.Env = append(cmd.Env, "GOMODCACHE="+cache)
	}
	if err := a.run(cmd); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return max(1, exit.ExitCode())
		}
		return a.fail(fmt.Errorf("cannot execute go: %w", err))
	}
	return 0
}

// Go has no uninstall command. Check the build metadata of every candidate
// before deleting either file so that unrelated commands are preserved.
// @brief Verify both binary identities before removing installed commands.
// @satisfies REQ-005 REQ-006 CTN-009 DES-005
func (a application) uninstall() int {
	if a.platform != "linux" {
		return a.manual("--uninstall", `bin="$(go env GOBIN)"; if [ -z "$bin" ]; then gp="$(go env GOPATH)"; bin="${gp%%:*}/bin"; fi; rm -f -- "$bin/systemmonitor" "$bin/sysmon"`)
	}
	data, err := exec.Command("go", "env", "-json", "GOBIN", "GOPATH").Output()
	if err != nil {
		return a.fail(fmt.Errorf("cannot execute go env: %w", err))
	}
	var env struct{ GOBIN, GOPATH string }
	if err = json.Unmarshal(data, &env); err != nil {
		return a.fail(err)
	}
	bin := env.GOBIN
	if bin == "" && env.GOPATH != "" {
		bin = filepath.Join(filepath.SplitList(env.GOPATH)[0], "bin")
	}
	if !filepath.IsAbs(bin) {
		return a.fail(errors.New("cannot resolve Go installation directory"))
	}
	var paths []string
	for _, name := range []string{program, shortName} {
		path := filepath.Join(bin, name)
		info, err := buildinfo.ReadFile(path)
		if os.IsNotExist(err) || errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || info.Path != module+"/cmd/"+name {
			return a.fail(fmt.Errorf("refusing to remove unrelated executable: %s", path))
		}
		paths = append(paths, path)
	}
	for _, path := range paths {
		if err := os.Remove(path); err != nil {
			return a.fail(err)
		}
	}
	return 0
}
