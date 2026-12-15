package cli

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rivo/uniseg"
)

// @satisfies TST-003 TST-004 TST-014 REQ-003 REQ-004 REQ-006 REQ-032 REQ-033 REQ-034 REQ-035 REQ-036 REQ-037
func TestManagementCommands(t *testing.T) {
	for _, platform := range []string{"linux", "darwin"} {
		for _, channel := range []string{"", "--dev", "--develop"} {
			for _, force := range []bool{false, true} {
				t.Run(platform+channel+map[bool]string{true: "-force"}[force], func(t *testing.T) {
					home := t.TempDir()
					path := filepath.Join(home, ".config", program)
					if err := os.MkdirAll(path, 0700); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(path, "config.json"), []byte(`{"version_check":{"disable-version-check":"yes"}}`), 0600); err != nil {
						t.Fatal(err)
					}
					var out, diagnostic bytes.Buffer
					a := application{home: home, platform: platform, out: &out, stderr: &diagnostic}
					flags := []string{"--upgrade"}
					argv := []string{"go", "install"}
					source, revision := "https://proxy.golang.org", "@latest"
					if channel != "" {
						flags = append(flags, channel)
						source, revision = "direct", "@develop"
					}
					if force {
						flags = append(flags, "--force")
						argv = append(argv, "-a", "-modcacherw")
					}
					argv = append(argv, module+"/cmd/"+program+revision, module+"/cmd/"+shortName+revision)
					t.Setenv("GOMODCACHE", home)
					calls := 0
					cache := ""
					a.run = func(cmd *exec.Cmd) error {
						calls++
						if !slices.Equal(cmd.Args, argv) || !slices.Contains(cmd.Environ(), "GOPROXY="+source) {
							t.Fatalf("invalid command %q", cmd.Args)
						}
						for _, env := range cmd.Environ() {
							if strings.HasPrefix(env, "GOMODCACHE=") {
								cache = strings.TrimPrefix(env, "GOMODCACHE=")
							}
						}
						if (cache == home) == force {
							t.Fatalf("cache %s, force %t", cache, force)
						}
						if _, err := os.Stat(cache); err != nil {
							t.Fatal(err)
						}
						return nil
					}
					if rc := a.dispatch(flags); rc != 0 {
						t.Fatal(rc, diagnostic.String())
					}
					if platform == "linux" {
						if calls != 1 || out.Len() != 0 {
							t.Fatal(calls, out.String())
						}
						if force {
							if _, err := os.Stat(cache); !os.IsNotExist(err) {
								t.Fatal("temporary cache remains")
							}
						}
						a.run = func(*exec.Cmd) error { return errors.New("unavailable") }
						if a.dispatch(flags) != 1 || !strings.Contains(diagnostic.String(), "cannot execute go: unavailable") {
							t.Fatal(diagnostic.String())
						}
					} else {
						if calls != 0 || !strings.Contains(out.String(), "WARNING: --upgrade") || !strings.Contains(out.String(), "GOPROXY="+source) || !strings.Contains(out.String(), strings.Join(argv, " ")) {
							t.Fatal(calls, out.String())
						}
						out.Reset()
						if a.dispatch([]string{"--uninstall"}) != 0 || !strings.Contains(out.String(), "WARNING: --uninstall") || !strings.Contains(out.String(), "rm -f --") {
							t.Fatal(out.String())
						}
					}
				})
			}
		}
	}
}

// @satisfies TST-009 TST-024 TST-028 REQ-047 DES-013
func TestDisplayWidthAndVersionTuples(t *testing.T) {
	rows := table([]string{"A", "B"}, [][]string{{"日本", "e\u0301"}, {"a", "b"}})
	for _, line := range rows {
		if uniseg.StringWidth(line) != uniseg.StringWidth(rows[0]) {
			t.Fatalf("unequal width: %s", line)
		}
	}
	if got := versionTuple("V3..rc1.12beta.999999999999999999999999"); !slices.Equal(got, []uint64{3, 0, 0, 12, ^uint64(0)}) {
		t.Fatal(got)
	}
}

// @satisfies DES-014 REQ-017 REQ-018
func TestAtomicFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := persist(path, object{"invalid": func() {}}); err == nil {
		t.Fatal("invalid value persisted")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "{}" {
		t.Fatal(string(data), err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatal("temporary file remained", entries, err)
	}
}
