package agent

import "github.com/viniemm/topdown/internal/util"

// launchOnly are the rest of Omarchy's agents: launchable now, full adapters later (M2).
var launchOnly = [][2]string{
	{"codex", "Codex"}, {"opencode", "OpenCode"}, {"copilot", "GitHub Copilot"}, {"crush", "Crush"},
	{"grok", "Grok"}, {"cursor-agent", "Cursor CLI"}, {"amp", "Amp"}, {"kimi", "Kimi"},
	{"qwen", "Qwen Code"}, {"kiro-cli", "Kiro"}, {"kilo", "Kilo"}, {"devin", "Devin CLI"}, {"muse", "Muse Code"},
	{"ori", "Ori"}, {"dsh", "DeepSeek Harness"}, {"mcode", "MiniMax Code"}, {"freebuff", "Freebuff"},
	{"commandcode", "Command Code"}, {"openclaw", "OpenClaw"},
}

// prompts are how the launch-only agents start an interactive session on a
// first message, as omarchy-agent passes one. Kimi, Crush and Amp only take
// one for a single non-interactive turn, so they have none.
var prompts = map[string]func(string) []string{
	"codex": dashed, "grok": dashed, "muse": dashed, "mcode": dashed, "devin": dashed,
	"opencode": flag("--prompt"), "copilot": flag("--interactive"),
	"cursor-agent": func(t string) []string { return []string{"agent", "--", t} },
	"qwen":         func(t string) []string { return []string{"--prompt-interactive=" + t} },
	"kilo":         func(t string) []string { return []string{"--prompt=" + t} },
	"ori":          func(t string) []string { return []string{"--interactive", "--prompt", t} },
}

// launchArgs are what omarchy-agent adds for a launch-only agent, used when
// launching it directly: Ori's agent is its `code` subcommand.
var launchArgs = map[string][]string{"ori": {"code"}}

// All is every agent topdown knows, full adapters first.
var All = func() []*Adapter {
	all := []*Adapter{Claude, Omp, Pi, Hermes, Agy}
	for _, a := range launchOnly {
		all = append(all, &Adapter{ID: a[0], Label: a[1], Bin: a[0], LaunchArgs: launchArgs[a[0]], Prompt: prompts[a[0]]})
	}
	return all
}()

var byID = func() map[string]*Adapter {
	m := map[string]*Adapter{}
	for _, a := range All {
		m[a.ID] = a
	}
	return m
}()

// Get returns the adapter for an agent id, or nil.
func Get(id string) *Adapter { return byID[id] }

func (a *Adapter) Installed() bool { return util.Which(a.Bin) != "" }

// Live lists the open sessions of the given agents: id -> pid.
func Live(ids ...string) map[string]int {
	live := map[string]int{}
	for _, id := range ids {
		if a := Get(id); a != nil {
			if l, ok := a.Sessions.(Liver); ok {
				for sid, pid := range l.Live() {
					live[sid] = pid
				}
			}
		}
	}
	return live
}
