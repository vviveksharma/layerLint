# Releasing LayerLint

GoReleaser builds binaries, checksums, Homebrew formula (optional), and GHCR images (optional).

## One-time setup (manual)

1. **Homebrew tap repo**: create public `vviveksharma/homebrew-tap`. GoReleaser publishes a **Cask** under `Casks/` (not a Formula).
2. **GHCR**: enable packages for the repo; grant the release workflow `packages: write`. Images: `ghcr.io/vviveksharma/layerlint`.
3. **Secrets** (repo or org):
   - `GITHUB_TOKEN` is usually enough for releases + GHCR when permissions are set.
   - If the tap lives in another repo, add a PAT with `contents: write` on the tap (GoReleaser Homebrew docs).
4. **GitHub Action Marketplace**: after the composite `action.yml` is stable, submit/update the Marketplace listing.
5. Publish a release that uses the **new** asset names (`layerlint_<ver>_<Os>_<Arch>…`). Until then, `install.sh` / the composite action may fail against older `layerLint_*` assets.

## Cut a release

```bash
git tag vX.Y.Z
git push origin vX.Y.Z
# release.yml / GoReleaser should build and publish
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

- Asset names match `layerlint_${VERSION}_Linux_x86_64.tar.gz` etc.
- `checksums.txt` is present.
- `curl -sSL …/install.sh | sh` installs and verifies checksums.
- `uses: vviveksharma/layerLint@vX.Y.Z` works in a test workflow.
