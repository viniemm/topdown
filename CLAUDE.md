# topdown

## Releasing a version

Every tagged version gets a CHANGELOG.md entry. The release workflow puts
that version's section at the top of the GitHub release notes, and it fails
if the section is missing.

1. Commit the feature work.
2. Version-bump commit, `topdown X.Y.Z: <what's new>`:
   - CHANGELOG.md: move what's under `[Unreleased]` into a new
     `## [X.Y.Z] - YYYY-MM-DD` section (Added / Changed / Fixed / Removed;
     short, user-facing bullets), and add its link at the bottom
   - the version in README.md (install links), packaging/nfpm.yaml,
     pkgbuild/PKGBUILD, aur/topdown/PKGBUILD and aur/topdown/.SRCINFO, with
     the AUR sha256sums set to SKIP
3. `git tag -a vX.Y.Z -m "topdown X.Y.Z"` on that commit, then push main and the tag.
4. Put the sha256 of the GitHub tag tarball in aur/topdown/PKGBUILD and
   .SRCINFO, and commit that as `aur/topdown: the vX.Y.Z tarball's checksum`.
