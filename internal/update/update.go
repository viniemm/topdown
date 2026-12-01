// Package update knows whether a newer topdown has been released: the latest
// GitHub release, asked for at most once a day and cached in
// ~/.cache/topdown/latest.json. The request carries nothing but the repo name.
package update

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/viniemm/topdown/internal/util"
)

const (
	releaseURL = "https://api.github.com/repos/viniemm/topdown/releases/latest"
	// every is how long a check stays fresh.
	every   = 24 * time.Hour
	timeout = 5 * time.Second
)

type cached struct {
	Latest  string    `json:"latest"` // a version, without the v
	Checked time.Time `json:"checked"`
}

func cacheFile() string { return filepath.Join(util.CacheDir(), "latest.json") }

func load() (cached, bool) {
	var c cached
	b, err := os.ReadFile(cacheFile())
	if err != nil || json.Unmarshal(b, &c) != nil {
		return c, false
	}
	return c, true
}

// Latest is the newest release seen by the last check ("" before any), and
// whether that check is old enough to make again.
func Latest() (version string, stale bool) {
	c, ok := load()
	return c.Latest, !ok || time.Since(c.Checked) > every
}

// Check asks GitHub for the latest release and caches it. A failed check is
// cached too (keeping what was known), so being offline costs one try a day.
func Check() string {
	c, _ := load()
	if v, err := fetch(); err == nil {
		c.Latest = v
	}
	c.Checked = time.Now()
	if b, err := json.Marshal(c); err == nil {
		os.MkdirAll(util.CacheDir(), 0o755)
		util.WriteFileAtomic(cacheFile(), b, 0o644)
	}
	return c.Latest
}

func fetch() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releaseURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "topdown")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", &statusError{resp.StatusCode}
	}
	var rel struct {
		Tag string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return "", err
	}
	return strings.TrimPrefix(rel.Tag, "v"), nil
}

type statusError struct{ code int }

func (e *statusError) Error() string { return "GitHub answered " + strconv.Itoa(e.code) }

// Newer: latest is a later release than current (both X.Y.Z, an optional v;
// anything else, like a dev build, is never behind).
func Newer(latest, current string) bool {
	l, ok1 := parse(latest)
	c, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var out [3]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	v, _, _ = strings.Cut(v, "-") // 0.11.0-1: the package release
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
