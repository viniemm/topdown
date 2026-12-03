package update

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/viniemm/topdown/internal/util"
)

// LatestPage is the latest release's page, with its install commands.
const LatestPage = repoURL + "/releases/latest"

const (
	repoURL     = "https://github.com/viniemm/topdown"
	releasesURL = "https://api.github.com/repos/viniemm/topdown/releases?per_page=50"
	// noteBullets caps the changelog bullets each version brings to the prompt.
	noteBullets = 8
)

// Release is one published version: its changelog section and file names.
type Release struct {
	Version string
	Notes   string   // the changelog section (the body above the install commands)
	Assets  []string // file names attached to the release
}

// Releases are the versions after current up to latest, newest first.
func Releases(current, latest string) ([]Release, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "topdown")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &statusError{resp.StatusCode}
	}
	var rels []struct {
		Tag    string `json:"tag_name"`
		Body   string `json:"body"`
		Draft  bool   `json:"draft"`
		Assets []struct {
			Name string `json:"name"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rels); err != nil {
		return nil, err
	}
	var out []Release
	for _, r := range rels {
		v := strings.TrimPrefix(r.Tag, "v")
		if r.Draft || !Newer(v, current) || Newer(v, latest) {
			continue
		}
		rel := Release{Version: v, Notes: changelog(r.Body)}
		for _, a := range r.Assets {
			rel.Assets = append(rel.Assets, a.Name)
		}
		out = append(out, rel)
	}
	return out, nil
}

// changelog is a release body's changelog section: release notes lead with
// it, then the install commands under a bold heading, then the compare link.
func changelog(body string) string {
	var keep []string
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "**") {
			break
		}
		keep = append(keep, line)
	}
	return strings.TrimSpace(strings.Join(keep, "\n"))
}

// Short is a changelog section cut down for a prompt: its headings and up to
// noteBullets bullets, each on one line.
func Short(notes string) string {
	var out []string
	bullets := 0
	for _, line := range strings.Split(notes, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "#"):
			out = append(out, strings.TrimSpace(strings.TrimLeft(t, "#"))+":")
		case strings.HasPrefix(t, "- "):
			if bullets++; bullets <= noteBullets {
				out = append(out, "- "+strings.TrimPrefix(t, "- "))
			}
		case t != "" && len(out) > 0 && strings.HasPrefix(out[len(out)-1], "- "):
			out[len(out)-1] += " " + t // a bullet's wrapped line
		}
	}
	if bullets > noteBullets {
		out = append(out, fmt.Sprintf("- … and %d more", bullets-noteBullets))
	}
	return strings.Join(out, "\n")
}

// Install is how this copy of topdown got onto the machine.
type Install struct {
	Exe string // the running binary
	// Manager is "pacman", "dpkg" or "rpm" when a package manager owns Exe,
	// else "" (bin/install from a checkout, or a copied binary).
	Manager string
	Package string // the owning package and its version, as the manager says
}

// Detect asks the package managers present which package owns the binary.
func Detect() Install {
	exe, _ := os.Executable()
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	in := Install{Exe: exe}
	for _, m := range []struct {
		name, bin string
		args      []string
	}{
		{"pacman", "pacman", []string{"-Qo", exe}},
		{"dpkg", "dpkg", []string{"-S", exe}},
		{"rpm", "rpm", []string{"-qf", exe}},
	} {
		if util.Which(m.bin) == "" {
			continue
		}
		if out, err := exec.Command(m.bin, m.args...).Output(); err == nil {
			in.Manager, in.Package = m.name, strings.TrimSpace(string(out))
			return in
		}
	}
	return in
}

// asset is the release file for this machine's package format, by suffix.
func asset(rel Release, suffixes ...string) string {
	for _, a := range rel.Assets {
		for _, s := range suffixes {
			if strings.HasSuffix(a, s) {
				return a
			}
		}
	}
	return ""
}

// steps are the commands that upgrade this install to rel.
func (in Install) steps(rel Release) string {
	dl := repoURL + "/releases/download/v" + rel.Version + "/"
	amd := runtime.GOARCH == "amd64"
	var file string
	switch in.Manager {
	case "pacman":
		if amd {
			file = asset(rel, "-x86_64.pkg.tar.zst")
		}
		if file != "" {
			return "It's a pacman package. Download the release package first (given a URL, pacman wants a .sig the packages don't have yet), then install it:\n" +
				"  curl -LO " + dl + file + "\n  sudo pacman -U ./" + file
		}
		return "It's a pacman package, but the release has no package for this machine's architecture. Build it from a checkout of " + repoURL + " (git pull, or a fresh clone at tag v" + rel.Version + ") with bin/install, which runs makepkg -si."
	case "dpkg":
		if file = asset(rel, map[bool]string{true: "_amd64.deb", false: "_arm64.deb"}[amd]); file != "" {
			return "It's a Debian package:\n  curl -LO " + dl + file + "\n  sudo apt install ./" + file
		}
	case "rpm":
		if file = asset(rel, map[bool]string{true: ".x86_64.rpm", false: ".aarch64.rpm"}[amd]); file != "" {
			return "It's an RPM package:\n  sudo dnf install " + dl + file
		}
	}
	return "No package manager owns it, so it was most likely built from a git checkout with bin/install (into ~/.local, /usr/local or $PREFIX). Find that checkout, git pull (or check out v" + rel.Version + "), and run bin/install again with the same options; failing that, clone " + repoURL + " and run bin/install."
}

// Prompt is the first message for the agent that upgrades topdown from
// current to the newest of rels (newest first; empty when the release notes
// couldn't be fetched).
func Prompt(current, latest string, in Install, rels []Release) string {
	target := Release{Version: latest}
	if len(rels) > 0 {
		target = rels[0]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Upgrade topdown (my coding-agent launcher) from %s to %s.\n\n", current, latest)
	fmt.Fprintf(&b, "The running binary is %s", in.Exe)
	if in.Package != "" {
		fmt.Fprintf(&b, " (%s: %s)", in.Manager, in.Package)
	}
	b.WriteString(".\n")
	b.WriteString(in.steps(target) + "\n\n")
	b.WriteString("topdown closed itself so the upgrade doesn't clash with it. Commands that need sudo need my password: if you can't run them, give me the exact command to run. When it's done, check `topdown --version` says " + latest + ".\n")
	if len(rels) == 0 {
		fmt.Fprintf(&b, "\nWhat's new is in the release notes: %s/releases (I couldn't fetch them).\n", repoURL)
		return b.String()
	}
	b.WriteString("\nThen give me a short summary of what's new, from these release notes:\n")
	for _, r := range rels {
		fmt.Fprintf(&b, "\n%s\n%s\n", r.Version, Short(r.Notes))
	}
	return b.String()
}
