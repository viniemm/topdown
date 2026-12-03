package update

import (
	"runtime"
	"strings"
	"testing"
)

const body = "### Added\n- One.\n- Two,\n  wrapped.\n\n### Fixed\n- Three.\n\n**Arch / Omarchy**\n\n```\ncurl …\n```\n"

func TestChangelogStopsAtInstallCommands(t *testing.T) {
	if got := changelog(body); strings.Contains(got, "Arch") || !strings.HasSuffix(got, "- Three.") {
		t.Fatalf("got %q", got)
	}
}

func TestShort(t *testing.T) {
	want := "Added:\n- One.\n- Two, wrapped.\nFixed:\n- Three."
	if got := Short(changelog(body)); got != want {
		t.Fatalf("got %q", got)
	}
	many := "### Added\n" + strings.Repeat("- x\n", noteBullets+3)
	if got := Short(many); !strings.HasSuffix(got, "- … and 3 more") {
		t.Fatalf("got %q", got)
	}
}

func TestPromptPacman(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("release packages are x86_64")
	}
	rel := Release{Version: "0.13.0", Notes: changelog(body),
		Assets: []string{"topdown_0.13.0-1_amd64.deb", "topdown-0.13.0-1-x86_64.pkg.tar.zst", "topdown-0.13.0-1-x86_64.pkg.tar.zst.sha256"}}
	p := Prompt("0.12.0", "0.13.0", Install{Exe: "/usr/bin/topdown", Manager: "pacman", Package: "topdown 0.12.0-1"}, []Release{rel})
	for _, want := range []string{
		"from 0.12.0 to 0.13.0",
		"curl -LO https://github.com/viniemm/topdown/releases/download/v0.13.0/topdown-0.13.0-1-x86_64.pkg.tar.zst\n",
		"sudo pacman -U ./topdown-0.13.0-1-x86_64.pkg.tar.zst\n",
		"0.13.0\nAdded:\n- One.",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("missing %q in:\n%s", want, p)
		}
	}
}

func TestPromptWithoutNotes(t *testing.T) {
	p := Prompt("0.12.0", "0.13.0", Install{Exe: "/home/u/.local/bin/topdown"}, nil)
	if !strings.Contains(p, "bin/install") || !strings.Contains(p, "/releases (I couldn't fetch them)") {
		t.Fatalf("got:\n%s", p)
	}
}
