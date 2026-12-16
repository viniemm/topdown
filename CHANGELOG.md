# Changelog

What changed in each version of topdown, newest first. Versions before
0.5.0 are omarchy-agent-launcher, the bash/fzf launcher topdown replaced.
Only v0.4.4 and v0.9.3 onwards were tagged; the others are the commit that
set the version. From 0.12.0 on, versions follow the rules in
[docs/RELEASING.md](docs/RELEASING.md).

## [Unreleased]

## [0.14.0] - 2026-12-16

### Added
- Antigravity conversations can be deleted (through
  `agy conversations clean`), and its launch sheet offers Effort, Mode and
  Sandbox.
- More agents start on a first message, the way `omarchy-agent` passes one:
  Cursor, Qwen Code, Kilo, Ori, Muse, MiniMax Code and Devin, so the
  ↑ Upgrade row works with them as the default agent.

### Changed
- Agent names match Omarchy's: Cursor CLI, Muse Code, DeepSeek Harness,
  Devin CLI.

### Fixed
- Antigravity launched without Omarchy now skips permission prompts
  (`--dangerously-skip-permissions`), as it does under Omarchy, and
  subagents' conversations no longer show up as conversations of their own.
- Kiro and Command Code launch again under Omarchy: `omarchy-agent` no longer
  knows them, so topdown runs them directly. Ori launched without Omarchy
  starts its agent (`ori code`).

## [0.13.0] - 2026-12-03

### Added
- **↑ Upgrade to X.Y.Z available** at the bottom of Apps when a newer release
  is out. Enter there opens your default agent in a new window with how to
  upgrade this install (pacman, apt, dnf or `bin/install`) and a short
  changelog of the new versions, and closes topdown so the install doesn't
  clash with it.

### Changed
- **Breaking:** topdown is a launcher. Enter opens what you pick in a new
  terminal window, in the conversation's folder, and the hub stays open; its
  ● markers refresh when you come back to it. Alt-Enter is gone, and nothing
  runs in the hub's own terminal any more (`topdown launch` and
  `topdown resume` still do).

### Fixed
- Agent windows showed topdown's icon in the bar: they shared the hub's
  window class, which topdown's desktop entry claims. The hub's window is
  now class `topdown`, and agent windows keep their terminal's own, so a bar
  that recognises agents by title (Claude Code) shows their icon.

## [0.12.0] - 2026-12-01

### Added
- The version in the footer's right corner, and **↑ X.Y.Z available**
  there when a newer release is out (also in `topdown --version`). The
  check asks GitHub at most once a day, in the background; turn it off
  with `"checkUpdates": false` in settings.json or
  `TOPDOWN_NO_UPDATE_CHECK=1`.

## [0.11.0] - 2026-12-01

### Added
- A project's page has **+ New conversation** on top. Enter picks the
  agent (the ones used in that folder first, then the default, then the
  rest) and starts it there; Alt-Enter starts it in a new window.

## [0.10.0] - 2026-11-25

### Added
- **Projects** in the sidebar: one row per folder with conversations, most
  recently active first; Enter lists that folder's conversations.
- Conversation rows and the detail panel show the context size of the
  latest turn (input + cache tokens) for Claude, Pi and omp.
- A screenshot in the README.

### Changed
- An agent's page drops the agent column, a project's page the project
  column.
- The README's Arch install downloads the package first and runs
  `pacman -U` on the file (given a URL, pacman requires a signature).

## [0.9.4] - 2026-11-25

### Added
- `.deb` and `.rpm` packages for amd64 and arm64 on each release, built
  with nfpm and install-tested on debian:stable and fedora:latest. The
  release workflow can be run by hand to add packages to an existing
  release.

## [0.9.3] - 2026-11-25

### Added
- Agent pages: Enter on an agent shows **+ New conversation** on top and
  its conversations below. New opens a folder picker: the workdir first,
  zoxide's folders and the agent's projects as you type, Tab to complete
  a path, and **+ new folder** for a name that isn't one yet. Launches
  are added to zoxide.
- An open conversation running inside herdr switches to its pane, then
  focuses an attached client's window or attaches one.
- `workdir` in settings.json (default `~/Work`).
- → is Enter throughout the list; ← goes back.
- `topdown open` and Alt-Enter work without xdg-terminal-exec: `$TERMINAL`,
  else the first installed of foot, kitty, alacritty, ghostty, wezterm,
  ptyxis, gnome-terminal, konsole, xfce4-terminal and xterm. With no
  terminal at all they say so (through notify-send from a keybinding).
- `bin/install` works on any distro: Go build into `~/.local` (or
  `--system`), `--uninstall`, `PREFIX`/`DESTDIR`.
- An AUR-ready PKGBUILD in `aur/topdown`, and a release workflow that
  builds and publishes the Arch package on `v*` tags.

### Removed
- The header band: logo, landscape scenery and their animations. The
  selection fade, breathing markers and usage spinner stay.

### Changed
- Go dependencies updated; internal cleanup with no change in behaviour.

## [0.9.0] - 2026-11-23

### Added
- Procedural landscape in the header that follows the local hour (night,
  dawn, day, dusk) and reseeds daily; `TOPDOWN_SCENE` forces a scene.

### Fixed
- A breathing marker in the header alone didn't keep the animation
  ticking.

## [0.8.0] - 2026-11-23

### Added
- Logo band with the name, version and stats (apps, open conversations,
  default agent).
- Gradients on borders, the selection bar and usage meters.
- Animations: logo sweep and shimmer, selection fade-in, breathing
  markers on open conversations, a spinner while Ctrl-R refreshes usage
  in the background. Off with `"animations": false` in theme.json or
  `TOPDOWN_REDUCED_MOTION=1`.
- `topdown --version`.

## [0.7.0] - 2026-11-23

### Changed
- Rewritten in Go on Bubble Tea and Lip Gloss: one static ~10 MB binary,
  a 4 MB package instead of 50 MB, `topdown list` in ~7 ms instead of
  ~30 ms.
- True-colour theme from Omarchy's colors.toml, else the terminal's own
  palette, else 16 colours; agents, projects, timestamps and usage are
  colour-coded. Overrides in `~/.config/topdown/theme.json`.

### Fixed
- Claude titles were only read when `"type"` came first in the JSON.
- Agent colours could reshuffle when a non-agent name asked for one.

## [0.6.0] - 2026-11-23

### Changed
- topdown's own TUI layer replaces the omp dependency: the package goes
  from 161 MB to 50 MB, with no native files.

## [0.5.0] - 2026-11-23

### Changed
- omarchy-agent-launcher becomes **topdown**, a TypeScript app on Bun
  with a hub (sidebar scopes, fuzzy search, list, detail panel, key bar)
  and every 0.4.4 feature.
- Agent adapters: Claude Code in full with a launch sheet (^O: model,
  effort, permission mode, fork on resume, Chrome); Pi, omp, Hermes and
  Antigravity; Omarchy's other agents launch.
- Omarchy is optional: without it agents run directly.
- The Arch package `topdown` replaces `omarchy-agent-launcher`.

## [0.4.4] - 2026-11-23

### Added
- Ctrl-E / F2 renames a conversation in the agent's own format, or an
  app's label.
- Enter on an open conversation switches to its window instead of
  running it twice; conversation rows mark open ones (●).

### Fixed
- State left behind by killed pickers is cleaned up.

## [0.4.3] - 2026-11-23

### Added
- Ctrl-X / Del deletes a conversation (to the Trash, or the agent's own
  delete) or removes an app, after a confirm.
- Per-app `args` for every launch and resume; Hermes defaults to `--tui`.

### Changed
- ← in an agent's view always goes back, clearing a search.

## [0.4.1] - 2026-11-22

### Added
- One list: apps, then recent conversations from every agent, loading
  more as you scroll; typing searches up to 300.
- Tab jumps between apps and conversations; → on an app shows only its
  conversations, ← goes back.

### Fixed
- A millisecond timestamp crashed the list; typing froze after the first
  key during a reload.

## [0.2.0] - 2026-11-22

### Added
- Enter runs the agent in the picker's own window; Alt-Enter opens it in
  a separate window.

## [0.1.0] - 2026-11-22

### Added
- omarchy-agent-launcher: Super+A launches the default agent, Super+Shift+A
  opens an fzf picker of agents and TUI apps with plan usage and recent
  sessions; Enter resumes a conversation in its project folder.
- Arch package with a launcher entry and icon.

[Unreleased]: https://github.com/viniemm/topdown/compare/v0.14.0...HEAD
[0.14.0]: https://github.com/viniemm/topdown/releases/tag/v0.14.0
[0.13.0]: https://github.com/viniemm/topdown/releases/tag/v0.13.0
[0.12.0]: https://github.com/viniemm/topdown/releases/tag/v0.12.0
[0.11.0]: https://github.com/viniemm/topdown/releases/tag/v0.11.0
[0.10.0]: https://github.com/viniemm/topdown/releases/tag/v0.10.0
[0.9.4]: https://github.com/viniemm/topdown/releases/tag/v0.9.4
[0.9.3]: https://github.com/viniemm/topdown/releases/tag/v0.9.3
[0.4.4]: https://github.com/viniemm/topdown/tree/v0.4.4
