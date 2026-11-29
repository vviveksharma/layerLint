# Releasing LayerLint

GoReleaser builds binaries, checksums, the Homebrew cask, and GHCR images.

## One-time setup (manual)

1. **Homebrew tap repo**: create public `vviveksharma/homebrew-tap`. GoReleaser publishes a **Cask** at `Casks/layerlint.rb` (not a Formula); no manual directory setup is needed.
2. **GHCR permissions**: the release workflow declares `contents: write` and `packages: write`, then logs in to `ghcr.io` with `GITHUB_TOKEN`. Images are published as `ghcr.io/vviveksharma/layerlint`.
3. **GHCR package visibility**: after the first image publish, open the package settings and set visibility to **Public**:
   `https://github.com/users/vviveksharma/packages/container/layerlint/settings` → **Danger Zone** → **Change visibility** → **Public**. Confirm the package is linked to `vviveksharma/layerLint`.
4. **Pull request permission**: in the repository, open **Settings → Actions → General → Workflow permissions** and enable **Allow GitHub Actions to create and approve pull requests**. `.github/workflows/updated-version.yml` needs this to open the version-bump PR.
5. **Homebrew tap token (pending)**: the tap upload token is not configured yet. Add `HOMEBREW_TAP_GITHUB_TOKEN` and wire it into `.goreleaser.yml` / `release.yml` before relying on cask publishing. A missing token is not covered by `skip_upload: auto` (that only skips prerelease tags), so a stable release will fail at the Homebrew step until it is added.
6. **GitHub Action Marketplace**: after the composite `action.yml` is stable, submit/update the Marketplace listing.

Asset naming supports both casings: `install.sh`, the composite action, and the download page resolve the real archive name from `checksums.txt`, so legacy `layerLint_*` releases (v2.0.0 and earlier) and newer `layerlint_*` releases both work.

## Cut a release

```bash
git tag vX.Y.Z
git push origin vX.Y.Z
# release.yml / GoReleaser builds and publishes
```

Or run GoReleaser locally (requires tokens):

```bash
goreleaser release --clean
```

After the release is published, `.github/workflows/updated-version.yml` opens a
PR that updates `cmd/layerlint/cmd/version.go` to the release tag. Merge it so
local builds report the same version as the release (`layerlint version`).

Validate config anytime:

```bash
goreleaser check
```

## Verify after publish

- Release binaries report the tag with its `v` prefix (`layerlint version` → `vX.Y.Z`).
- Asset names are listed in `checksums.txt` as either `layerLint_${VERSION}_Linux_x86_64.tar.gz` (legacy) or `layerlint_${VERSION}_Linux_x86_64.tar.gz` (new).
- `curl -sSL …/install.sh | sh` resolves the exact name from `checksums.txt`, installs, and verifies checksums against the current release.
- `docker pull ghcr.io/vviveksharma/layerlint:vX.Y.Z` works and the package is public.
- The cask appears in `vviveksharma/homebrew-tap` once the tap token is configured.
- `uses: vviveksharma/layerLint@vX.Y.Z` works in a test workflow.
