# Release Corsarr

Release Please tracks one version for the CLI and Desktop. It updates
`VERSION`, the Desktop bundle metadata, the frontend package version,
the installation guide, and `CHANGELOG.md` in the release PR.

## Prepare and publish

1. Use Conventional Commits on `main`. Use `fix:` for a patch, `feat:` for
   a minor release, and `!` or a `BREAKING CHANGE` footer for a major release.
2. Review the release PR that Release Please opens or updates. For a candidate
   build before merging, run **Release** on the PR branch with `publish`
   unchecked. That run builds the Desktop packages and a CLI snapshot.
   Review the changelog, third-party notices, and SBOMs. Verify the artifact
   attestations and run the [Desktop acceptance checks](DESKTOP_ACCEPTANCE.md)
   appropriate to the changes.
3. Merge the release PR when the version is ready to publish. Release Please
   creates a tag and a GitHub draft release, then dispatches **Release** on
   that exact tag. The workflow runs its checks and builds the CLI and Desktop
   packages. GoReleaser uploads the packages, checksums, and SBOMs to the draft
   before making it public. The website deploys from the same tag afterward.

The macOS Desktop build is supported. Windows and Linux Desktop builds are
experimental previews. The CLI is supported on all published platforms.

## Retry publication

Rerun failed jobs if **Release** fails. If the dispatch did not start, run
**Release** on the draft's tag with `publish` checked. The existing draft and
its notes are reused. If only the website deployment fails, rerun that job
from the same release or dispatch **Publish website** on the published tag.

The integration uses `GITHUB_TOKEN`. The repository setting **Allow GitHub
Actions to create and approve pull requests** enables the bot to open its PR.
GitHub may ask a maintainer to approve checks on a bot-created PR.

## Local validation

```bash
go mod verify
go vet ./...
go test -race ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.6.0 ./...
go run ./tools/notices
git diff --exit-code -- THIRD_PARTY_NOTICES.md
pnpm --dir desktop/frontend install --frozen-lockfile
pnpm --dir desktop/frontend test
pnpm --dir desktop/frontend run quality
pnpm --dir desktop/frontend run build
```
