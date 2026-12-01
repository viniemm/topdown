# topdown

## Changelog and releases

The rules are in docs/RELEASING.md. In short:

- A commit that changes what users see adds a bullet under `## [Unreleased]`
  in CHANGELOG.md, in the same commit (Added / Changed / Deprecated / Removed
  / Fixed / Security; a `**Breaking:**` prefix when an existing setup stops
  working as it did). Refactors, tests, CI and internal docs need none.
- That section decides the version: Removed or Breaking bumps minor while 0.x
  (major from 1.0), Added / Changed / Deprecated bump minor, and only Fixed /
  Security bumps patch. An empty section means no release.
- `scripts/release check` says whether a release is due, and flags commits
  that touched the app with no changelog entry. Don't tag by hand:
  `scripts/release publish "<what's new>"` does the whole release (changelog,
  version files, tag, push, AUR checksum), and only when the user asks for
  a release.
