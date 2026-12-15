package cli

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed colors.json
var colorJSON []byte

// @satisfies REQ-026 REQ-040 REQ-041
var colors = func() struct{ Notifications, Palette map[string]string } {
	var c struct{ Notifications, Palette map[string]string }
	if err := json.Unmarshal(colorJSON, &c); err != nil {
		panic(err)
	}
	return c
}()

// @brief Write one colored notification followed by a reset.
// @satisfies DES-008 REQ-026
func (a application) notify(key, message string) error {
	_, err := fmt.Fprintln(a.out, colors.Palette[colors.Notifications[key]]+message+"\x1b[0m")
	return err
}

// The Go proxy encodes each uppercase ASCII letter as ! followed by lowercase.
// @brief Escape the module path for the Go proxy protocol.
// @satisfies REQ-009
func proxyURL() string {
	var path strings.Builder
	for _, c := range module {
		if c >= 'A' && c <= 'Z' {
			path.WriteByte('!')
			c += 'a' - 'A'
		}
		path.WriteRune(c)
	}
	return proxy + "/" + path.String() + "/@latest"
}

type source struct{ name, url, accept, key string }

var (
	index  = source{"Go proxy", proxyURL(), "application/json", "Version"}
	github = source{"GitHub", "https://api.github.com/repos/" + repository + "/releases/latest", "application/vnd.github+json", "tag_name"}
)

// @brief Query one version source and extract its JSON field.
// @satisfies CTN-006 REQ-009 REQ-028 REQ-029
func (a application) fetch(s source) (string, error) {
	req, err := http.NewRequest(http.MethodGet, s.url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", s.accept)
	req.Header.Set("User-Agent", program+"/"+Version)
	resp, err := a.client.Do(req)
	if err != nil {
		return "", networkError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return "", networkError(err)
	}
	var payload map[string]any
	if err = json.Unmarshal(data, &payload); err != nil {
		return "", fmt.Errorf("payload error: %s response is not valid JSON: %w", s.name, err)
	}
	value, _ := payload[s.key].(string)
	if value == "" {
		return "", fmt.Errorf("payload error: %s response misses %s", s.name, s.key)
	}
	return trimVersion(value), nil
}

// @brief Distinguish timeouts from other transport errors.
// @satisfies REQ-014
func networkError(err error) error {
	var e net.Error
	if errors.As(err, &e) && e.Timeout() {
		return fmt.Errorf("timeout (%w)", err)
	}
	return fmt.Errorf("network error: %w", err)
}

// @brief Remove one optional tag prefix.
// @satisfies REQ-029
func trimVersion(v string) string {
	if strings.HasPrefix(v, "v") || strings.HasPrefix(v, "V") {
		return v[1:]
	}
	return v
}

// @brief Parse leading digits of each version component.
// @satisfies REQ-047
func versionTuple(v string) []uint64 {
	parts := strings.Split(trimVersion(v), ".")
	numbers := make([]uint64, len(parts))
	for i, p := range parts {
		n := 0
		for n < len(p) && p[n] >= '0' && p[n] <= '9' {
			n++
		}
		// ParseUint saturates on overflow and returns zero for an empty prefix.
		numbers[i], _ = strconv.ParseUint(p[:n], 10, 64)
	}
	return numbers
}

// @brief Skip checks before the cached deadline.
// @satisfies REQ-008
func idle(path string, now int64) bool {
	data, err := os.ReadFile(path)
	var cache map[string]any
	if err != nil || json.Unmarshal(data, &cache) != nil {
		return false
	}
	until, ok := cache["idle_time_epoch"].(float64)
	return ok && float64(now) < until
}

// @brief Store the UTC check time and next eligible check.
// @satisfies REQ-010 REQ-011 REQ-013 REQ-015 REQ-031 REQ-046 CTN-007
func (a application) saveCache(path string, success bool) {
	delay := 24 * time.Hour
	if success {
		delay = time.Hour
	}
	now := a.now.UTC().Truncate(time.Second)
	until := now.Add(delay)
	cache := fmt.Sprintf(`{"last_check_epoch": %d, "last_check_human": "%s", "idle_time_epoch": %d, "idle_time_human": "%s"}`, now.Unix(), now.Format(time.RFC3339), until.Unix(), until.Format(time.RFC3339))
	if a.home != "" && os.MkdirAll(filepath.Dir(path), 0755) == nil {
		_ = os.WriteFile(path, []byte(cache), 0644)
	}
}

// @brief Check the module proxy and optionally report both sources.
// @satisfies REQ-002 REQ-007 REQ-012 REQ-014 REQ-027 REQ-030 REQ-045 DES-006 DES-007 CTN-008
func (a application) checkVersions(report bool) error {
	path := filepath.Join(a.home, ".cache", program, "check_version_idle-time.json")
	if !report && idle(path, a.now.Unix()) {
		return nil
	}
	latest, err := a.fetch(index)
	defer a.saveCache(path, err == nil)
	if !report {
		if err != nil {
			return a.notify("error_color", "Version check failed: "+err.Error())
		}
		if slices.Compare(versionTuple(latest), versionTuple(Version)) > 0 {
			return a.notify("new_version_color", fmt.Sprintf("New version available: %s (installed version: %s)", latest, Version))
		}
		return nil
	}
	values := []string{Version, latest, ""}
	for i, s := range []source{index, github} {
		if i == 1 {
			values[i+1], err = a.fetch(s)
		}
		if err != nil {
			if e := a.notify("error_color", fmt.Sprintf("Version check failed @ %s: %v", s.name, err)); e != nil {
				return e
			}
			values[i+1] = "unknown (" + err.Error() + ")"
		}
	}
	for i, label := range []string{"Current Installed", "Latest @ Go proxy", "Latest @ GitHub"} {
		if _, err := fmt.Fprintf(a.out, "%-18s : %s\n", label, values[i]); err != nil {
			return err
		}
	}
	return nil
}
