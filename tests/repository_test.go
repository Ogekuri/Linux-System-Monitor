//go:build linux

package tests

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Ogekuri/Linux-System-Monitor/src/cli"
)

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, output)
	}
	return string(output)
}

func sandbox(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "copy with spaces")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	run(t, "..", "cp", "-R", "go.mod", "go.sum", "eslint.config.mjs", "cmd", "src", "tests", "scripts", ".github", "README.md", "LICENSE", ".gitignore", ".galias.conf", dir)
	run(t, dir, "git", "init", "-q")
	run(t, dir, "git", "add", ".")
	return dir
}

// @satisfies TST-003 TST-031 REQ-005 REQ-048 DES-003 CTN-009
func TestBothBinariesAndUninstall(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("GOBIN", bin)
	run(t, "..", "go", "build", "-o", bin+"/", "./cmd/...")
	entries, err := os.ReadDir(bin)
	if err != nil || len(entries) != 2 {
		t.Fatal(entries, err)
	}
	config := gated(t)
	write(t, config, `{"version_check":{"disable-version-check":"yes"}}`)
	for _, name := range []string{program, shortName} {
		equal(t, run(t, bin, "./"+name, "--help"), help(t))
		equal(t, run(t, bin, "./"+name, "--get", setting), "\"yes\"\n")
	}
	long, short := filepath.Join(bin, program), filepath.Join(bin, shortName)
	backup := short + ".bak"
	if err := os.Rename(short, backup); err != nil {
		t.Fatal(err)
	}
	write(t, short, "user file")
	contains(t, invoke(t, 1, "--uninstall"), "refusing to remove unrelated executable")
	equal(t, read(t, short), "user file")
	if err := os.Rename(backup, short); err != nil {
		t.Fatal(err)
	}
	run(t, bin, long, "--uninstall")
	for _, path := range []string{long, short} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal(path, err)
		}
	}
	equal(t, invoke(t, 0, "--get", setting), "\"yes\"\n")
}

// @satisfies TST-012 TST-015 TST-020 TST-021 TST-038 DES-015 DES-016 DES-017 DES-018 DES-041 DES-042 DES-043 DES-083 DES-084 DES-085 DES-086 DES-087 DES-088 CTN-010
func TestReleaseWorkflow(t *testing.T) {
	workflow := read(t, "../.github/workflows/release-golang.yml")
	contains(t, workflow, "git merge-base --is-ancestor", "origin/master", "GITHUB_REF_NAME", "v$version", "needs: [check-branch, release]", "if: needs.check-branch.outputs.is_master == 'true'", "GOPROXY: https://proxy.golang.org", `go list -m "$module@$GITHUB_REF_NAME"`, "bash scripts/build.sh", "actions/upload-artifact@v5", "if-no-files-found: error", "needs: build", "actions/download-artifact@v6", "name: dist", "path: dist", "files: dist/*")
	for _, bad := range []string{"ubuntu-latest", "ACTIONS_ALLOW_USE_UNSECURE_NODE_VERSION", "FORCE_JAVASCRIPT_ACTIONS_TO_NODE24", "scripts/pre-release-check.sh", "go build", "id-token: write"} {
		if strings.Contains(workflow, bad) {
			t.Fatal(bad)
		}
	}
	if strings.Count(workflow, "runs-on: ubuntu-24.04") != strings.Count(workflow, "runs-on:") {
		t.Fatal("unpinned runner")
	}
	actions := []string{"actions/checkout@v5", "actions/setup-go@v6", "actions/upload-artifact@v5", "actions/download-artifact@v6", "mikepenz/release-changelog-builder-action@v6", "softprops/action-gh-release@v3"}
	count := 0
	for _, action := range actions {
		uses := "uses: " + action + "\n"
		contains(t, workflow, uses)
		count += strings.Count(workflow, uses)
	}
	if count != strings.Count(workflow, "uses: ") {
		t.Fatal("unreviewed action runtime")
	}
}

// @satisfies TST-030 TST-032 TST-035 TST-036 TST-040 TST-041 DES-019 DES-057 DES-059 DES-060 DES-070 DES-071 DES-072 DES-073 DES-091 DES-092 DES-093 DES-094 DES-095 DES-096 DES-097 DES-098 DES-099 DES-100
func TestProjectMetadata(t *testing.T) {
	contains(t, read(t, "../go.mod"), "module "+module+"\n", "go 1.22")
	readme := read(t, "../README.md")
	contains(t, readme, "Notification colors are not configurable", setting, "--uninstall", "--upgrade --develop", "--force", "--info", "--print-raw", "--unset")
	for _, mode := range []struct{ source, revision string }{{"https://proxy.golang.org", "latest"}, {"direct", "develop"}} {
		for _, flags := range []string{"", "-a -modcacherw "} {
			contains(t, readme, "GOPROXY="+mode.source+" go install "+flags+module+"/cmd/"+program+"@"+mode.revision+" "+module+"/cmd/"+shortName+"@"+mode.revision)
		}
	}
	lines := strings.Split(readme, "\n")
	fenced := false
	for i, line := range lines {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		if strings.HasPrefix(line, "# ") && !strings.HasPrefix(lines[i+1], "TODO:") {
			t.Fatal(line)
		}
		if i > 0 && regexp.MustCompile(`^[a-z]`).MatchString(line) && lines[i-1] != "" {
			t.Fatal("wrapped line", line)
		}
	}
	var galias struct {
		VerRules []struct{ Pattern, Regex string } `json:"ver_rules"`
	}
	data := read(t, "../.galias.conf")
	contains(t, data, `"master": "master"`, `"develop": "develop"`, `"work": "work"`, "scripts/build.sh", "scripts/pre-release-check.sh")
	if err := json.Unmarshal([]byte(data), &galias); err != nil || len(galias.VerRules) != 3 {
		t.Fatal(err, galias)
	}
	for _, rule := range galias.VerRules {
		files, err := filepath.Glob("../" + strings.ReplaceAll(rule.Pattern, "**/", ""))
		if err != nil || len(files) == 0 {
			t.Fatal(rule, err)
		}
		re := regexp.MustCompile(rule.Regex)
		for _, file := range files {
			matches := re.FindAllStringSubmatch(read(t, file), -1)
			if len(matches) == 0 {
				t.Fatal(file)
			}
			for _, m := range matches {
				equal(t, m[1], cli.Version)
			}
		}
	}
}

// @satisfies TST-019 TST-022 TST-023 TST-039 DES-040 DES-044 DES-045 DES-046 DES-047 DES-048 DES-049 DES-050 DES-051 DES-089 DES-090 CTN-011
func TestCleanAndIgnoreRules(t *testing.T) {
	dir := sandbox(t)
	contains(t, read(t, filepath.Join(dir, ".gitignore")), "!dist/", "!dist/**/*")
	for _, name := range []string{"target/file", "coverage.out"} {
		run(t, dir, "git", "check-ignore", "-v", "--no-index", name)
	}
	cmd := exec.Command("git", "check-ignore", "--no-index", "dist/artifact")
	cmd.Dir = dir
	if err := cmd.Run(); err == nil || cmd.ProcessState.ExitCode() != 1 {
		t.Fatal("distribution ignored")
	}
	cleanup := filepath.Join(dir, "scripts/clean.sh")
	targets := []string{"nested/target/old", "coverage.out", "coverage.html", "lcov.info", "cobertura.xml"}
	preserved := []string{"my file", "dist/target/asset", "dist/other", "tracked/target/file"}
	for _, name := range append(targets, preserved...) {
		write(t, filepath.Join(dir, name), name)
	}
	run(t, dir, "git", "add", "-f", "tracked/target/file")
	run(t, ".", cleanup)
	contains(t, run(t, ".", cleanup), "removed 0 generated")
	for _, name := range targets {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Fatal(name)
		}
	}
	for _, name := range preserved {
		equal(t, read(t, filepath.Join(dir, name)), name)
	}
	build := read(t, "../scripts/build.sh")
	if !strings.Contains(build, "./scripts/clean.sh") || strings.Index(build, "./scripts/clean.sh") > strings.Index(build, "go build") {
		t.Fatal("cleanup order")
	}
	for _, file := range []string{"build", "clean", "pre-release-check"} {
		script := read(t, "../scripts/"+file+".sh")
		if strings.Contains(script, "git clean -fdx") || strings.Contains(script, "git reset --hard") {
			t.Fatal(file)
		}
	}
}

func executable(t *testing.T, path, script string) {
	t.Helper()
	write(t, path, "#!/bin/bash\n"+script+"\n")
	if err := os.Chmod(path, 0755); err != nil {
		t.Fatal(err)
	}
}

// @satisfies TST-029 CTN-012 CTN-013 PRJ-002
func TestLauncher(t *testing.T) {
	bin := t.TempDir()
	script := "../scripts/" + program + ".sh"
	cmd := exec.Command(script)
	cmd.Env = []string{"PATH=" + bin}
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "go") {
		t.Fatal(string(out), err)
	}
	executable(t, filepath.Join(bin, "go"), `printf '%s\n' "$@"`)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	equal(t, run(t, ".", script, "--set", "a b", "c"), "run\n-mod=readonly\n./cmd/"+program+"\n--set\na b\nc\n")
}

// @satisfies TST-016
func TestBuildScript(t *testing.T) {
	dir := sandbox(t)
	write(t, filepath.Join(dir, "dist/old.tar.gz"), "previous archive")
	write(t, filepath.Join(dir, "dist/SHA256SUMS"), strings.Repeat("a", 64)+"  old.tar.gz\n")
	var sums string
	for i := 0; i < 2; i++ {
		write(t, filepath.Join(dir, "target/stale"), "stale")
		contains(t, run(t, ".", filepath.Join(dir, "scripts/build.sh")), "removed Go target directory: target")
		dist := filepath.Join(dir, "dist")
		files, err := os.ReadDir(dist)
		if err != nil || len(files) != 3 {
			t.Fatal(files, err)
		}
		run(t, dist, "sha256sum", "-c", "SHA256SUMS")
		latest := read(t, filepath.Join(dist, "SHA256SUMS"))
		if i > 0 {
			equal(t, latest, sums)
		}
		sums = latest
		contains(t, sums, program+"-"+cli.Version+"-source.tar.gz", program+"-"+cli.Version+"-linux-")
	}
}

// @satisfies TST-017 TST-018 TST-043 DES-027 DES-034 DES-035 DES-037 DES-039 DES-103 DES-104
func TestPreReleaseChecks(t *testing.T) {
	t.Setenv("BASH_ENV", "")
	dir := sandbox(t)
	// Keep the nested go test invocation limited to the CLI tests.
	if err := os.Remove(filepath.Join(dir, "tests/repository_test.go")); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "scripts/pre-release-check.sh")
	bin := t.TempDir()
	path := bin + ":" + os.Getenv("PATH")
	baseline := run(t, dir, "git", "status", "--porcelain", "--ignored")
	for _, status := range []string{"missing", "failure", "success"} {
		if status == "missing" {
			for _, tool := range []string{"git", "go", "readlink", "dirname", "mktemp", "cmp", "rm", "mkdir"} {
				full, err := exec.LookPath(tool)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(full, filepath.Join(bin, tool)); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", bin)
		} else {
			t.Setenv("PATH", path)
			code := "exit 9"
			if status == "success" {
				code = `[[ "$1" == static-check && "$2" == --prj-base && -d "$3" ]]`
			}
			executable(t, filepath.Join(bin, "cli-usereq"), code)
		}
		output, err := exec.Command(script).CombinedOutput()
		if status == "success" {
			if err != nil {
				t.Fatal(string(output), err)
			}
			contains(t, string(output), "all pre-release checks passed")
		} else if err == nil || !strings.Contains(string(output), "failed: static-source-check") {
			t.Fatal(string(output), err)
		}
		equal(t, run(t, dir, "git", "status", "--porcelain", "--ignored"), baseline)
	}
}

// @satisfies TST-054 PRJ-011 CTN-015 DES-115 DES-116 DES-117 DES-118 REQ-072 REQ-073
func TestSystemctlInstallAndUninstallScripts(t *testing.T) {
	for _, name := range []string{"systemctl_install.sh", "systemctl_uninstall.sh"} {
		script := read(t, "../scripts/"+name)
		contains(t, script, "#!/bin/bash", "# VERSION: "+cli.Version, "# AUTHORS: Ogekuri", "set -euo pipefail")
		if strings.Contains(script, "git clean -fdx") || strings.Contains(script, "git reset --hard") {
			t.Fatalf("destructive git command in %s", name)
		}
	}

	home := t.TempDir()
	xdgConfig := filepath.Join(home, "xdg-config")
	mockBin := t.TempDir()
	logFile := filepath.Join(t.TempDir(), "systemctl.log")

	// Create a fake systemmonitor binary and a mocked systemctl executable.
	fakeSysmon := filepath.Join(mockBin, "systemmonitor")
	executable(t, fakeSysmon, "exit 0")
	executable(t, filepath.Join(mockBin, "systemctl"), `printf '%s\n' "$*" >> "`+logFile+`"`)

	// Create a user config file that uninstall MUST preserve.
	userCfg := filepath.Join(home, ".config", program, "config.json")
	write(t, userCfg, `{"http_server":{"port":8090}}`)

	env := append(os.Environ(),
		"HOME="+home,
		"XDG_CONFIG_HOME="+xdgConfig,
		"PATH="+mockBin+":"+os.Getenv("PATH"),
	)

	// Run install with explicit --binary.
	installCmd := exec.Command("../scripts/systemctl_install.sh", "--binary", fakeSysmon)
	installCmd.Env = env
	if out, err := installCmd.CombinedOutput(); err != nil {
		t.Fatalf("systemctl_install.sh failed: %v\n%s", err, out)
	}

	unitFile := filepath.Join(xdgConfig, "systemd", "user", "systemmonitor.service")
	unit := read(t, unitFile)
	contains(t, unit,
		"Type=simple",
		"ExecStart="+fakeSysmon+" --serve",
		" -HUP $MAINPID",
		"KillMode=process",
		"KillSignal=SIGTERM",
		"TimeoutStopSec=20",
		"Restart=on-failure",
		"RestartForceExitStatus=75",
		"RestartSec=3",
		"SyslogIdentifier=systemmonitor",
		"StandardOutput=journal",
		"StandardError=journal",
		"NoNewPrivileges=true",
		"WantedBy=default.target",
	)
	contains(t, read(t, logFile),
		"--user daemon-reload",
		"--user enable --now systemmonitor.service",
	)

	// Run uninstall twice to verify idempotency and preservation of user config and binary.
	for i := 0; i < 2; i++ {
		uninstallCmd := exec.Command("../scripts/systemctl_uninstall.sh")
		uninstallCmd.Env = env
		if out, err := uninstallCmd.CombinedOutput(); err != nil {
			t.Fatalf("systemctl_uninstall.sh run %d failed: %v\n%s", i+1, err, out)
		}
		if _, err := os.Stat(unitFile); !os.IsNotExist(err) {
			t.Fatalf("unit file still exists after uninstall run %d", i+1)
		}
	}
	contains(t, read(t, logFile),
		"--user stop systemmonitor.service",
		"--user disable systemmonitor.service",
		"--user reset-failed systemmonitor.service",
	)
	equal(t, read(t, userCfg), `{"http_server":{"port":8090}}`)
	if _, err := os.Stat(fakeSysmon); err != nil {
		t.Fatalf("uninstall removed binary unexpectedly: %v", err)
	}
}
