# Versioning and releases

topdown follows [Semantic Versioning](https://semver.org) and keeps its
changelog in the [Keep a Changelog](https://keepachangelog.com) format.
`CHANGELOG.md`'s `[Unreleased]` section decides whether a release is due and
what kind it is, and `scripts/release` applies these rules.

## Every change

A commit that changes what users see adds a bullet under `[Unreleased]` in
the same commit, under one of these headings:

| Heading | For |
|---|---|
| Added | something new: a feature, a key, a setting, a command, a package |
| Changed | something that works differently than before |
| Deprecated | something that still works but is going away |
| Removed | something that's gone |
| Fixed | a bug fixed |
| Security | a vulnerability fixed |

Start a bullet with `**Breaking:**` when an existing setup stops working
as it did, and say what to do instead. Breaking changes include:

- removing or renaming a command, flag, setting or key binding, or making
  one do something else
- moving a config file or changing its format without migrating it
- dropping a supported agent, distro or package format
- raising what topdown needs to run or build: a dependency, or the Go
  version

These need no changelog entry and never cause a release on their own:
refactors, tests, CI, comments, and docs that don't change what's
documented about behaviour.

## Which number goes up

From the bullets under `[Unreleased]`:

| What's there | 0.x (now) | from 1.0 |
|---|---|---|
| a `**Breaking:**` bullet, or anything under Removed | minor | **major** |
| anything under Added, Changed or Deprecated | minor | minor |
| only Fixed or Security | patch | patch |
| nothing | no release | no release |

The biggest row that matches wins. Before 1.0, breaking changes bump the
minor version, as SemVer allows for 0.x. **1.0.0** is a deliberate call,
made once the command line, `settings.json`, `apps.json` and the key
bindings are something we're willing to keep stable.

## When to release

- `scripts/release check` says whether a release is due and which version
  it would be. It also warns when commits since the last tag touched the
  app but `[Unreleased]` is empty, which means an entry was forgotten or
  the changes are internal.
- Release fixes promptly. Batch features if you like, but don't hold back
  a finished one.
- Only `scripts/release` makes tags. Every tag is a release, and every
  release has a changelog section. The release workflow fails without one.

## Publishing a release

```
scripts/release publish "<what's new, a few words>"
```

On a clean, pushed `main`, this:

1. runs `go vet` and `go test`
2. works out the next version from the rules above
3. turns `[Unreleased]` into `## [X.Y.Z] - date` and adds its link
4. puts the new version in README.md, packaging/nfpm.yaml,
   pkgbuild/PKGBUILD, aur/topdown/PKGBUILD and aur/topdown/.SRCINFO
   (AUR checksum SKIP)
5. commits `topdown X.Y.Z: <what's new>`, tags `vX.Y.Z` (annotated) and
   pushes both
6. puts the tag tarball's sha256 in the AUR files and commits and pushes
   `aur/topdown: the vX.Y.Z tarball's checksum`

The tag starts the release workflow, which builds and tests the packages
and publishes them with that version's changelog section as the notes.
`scripts/release publish --dry-run` shows the version and the notes without
changing anything.
