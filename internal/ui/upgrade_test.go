package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/viniemm/topdown/internal/config"
	"github.com/viniemm/topdown/internal/testhome"
)

// upgradeHub is a hub at 0.12.0 that knows 0.13.0 is out, with Claude Code as
// the default agent; acts collects what it carries out.
func upgradeHub(t *testing.T, acts *[]Result) *Hub {
	home := testhome.New(t)
	t.Setenv("TOPDOWN_NO_UPDATE_CHECK", "")
	t.Setenv("PATH", filepath.Join(home, "bin")) // no omarchy-agent, no pacman
	cache := filepath.Join(home, ".cache/topdown")
	os.MkdirAll(cache, 0o755)
	b, _ := json.Marshal(map[string]any{"latest": "0.13.0", "checked": time.Now()})
	os.WriteFile(filepath.Join(cache, "latest.json"), b, 0o644)
	config.SaveApps([]config.App{{ID: "claude", Label: "Claude Code", Agent: "claude"}})
	config.SetDefault("claude")
	return New(Options{Version: "0.12.0", Act: func(r Result) error { *acts = append(*acts, r); return nil }})
}

func TestUpgradeRowEndsApps(t *testing.T) {
	var acts []Result
	h := upgradeHub(t, &acts)
	n := len(h.rows)
	if h.rows[n-1].kind != rowUpgrade || h.rows[n-2].kind != rowAdd || h.cursor != 0 {
		t.Fatalf("rows %v, cursor %d", h.rows, h.cursor)
	}
}

func TestUpgradeWithAgentThatCantTakeAPrompt(t *testing.T) {
	var acts []Result
	h := upgradeHub(t, &acts)
	config.SetDefault("hermes")
	h.cursor = len(h.rows) - 1
	if cmd := h.activate(nil); cmd != nil || len(acts) != 0 {
		t.Fatalf("launched %v", acts)
	}
	if h.modal == nil || h.modal.lines[0] != "Agent unavailable." || !strings.Contains(h.modal.lines[1], "github.com/viniemm/topdown/releases/latest") {
		t.Fatalf("modal %+v", h.modal)
	}
}

func TestUpgradeStartsDefaultAgentOnPromptAndCloses(t *testing.T) {
	var acts []Result
	h := upgradeHub(t, &acts)
	h.cursor = len(h.rows) - 1
	if cmd := h.activate(nil); cmd == nil {
		t.Fatal("the hub should close")
	}
	if len(acts) != 1 {
		t.Fatalf("acts %v", acts)
	}
	r := acts[0]
	if r.Action != "launch" || r.App.Agent != "claude" || !r.Quit || filepath.Base(r.Cwd) != "upgrade" {
		t.Fatalf("got %+v", r)
	}
	if len(r.Extra) != 1 || !strings.HasPrefix(r.Extra[0], "Upgrade topdown (my coding-agent launcher) from 0.12.0 to 0.13.0.") {
		t.Fatalf("extra %q", r.Extra)
	}
}

func TestNoUpgradeRowWhenCurrent(t *testing.T) {
	var acts []Result
	h := upgradeHub(t, &acts)
	h.opts.Version = "0.13.0"
	h.reload(false)
	if slices.ContainsFunc(h.rows, func(r row) bool { return r.kind == rowUpgrade }) {
		t.Fatal("upgrade row on the latest version")
	}
}
