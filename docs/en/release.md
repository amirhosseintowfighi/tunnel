# Releasing

[فارسی](../release.md), with the final audit checklist

## Once: the signing key

On your own computer, not on a server and not in CI:

```bash
lane/scripts/release-key.sh ~/fastlane-release.key
```

- Put the content of that file into GitHub as the secret `RELEASE_KEY` (*Settings, Secrets and variables, Actions*).
- Commit the two files the script changed: `lane/internal/update/release.pub` and `lane/install.sh`.
- Keep a copy of the key somewhere safe. **If it is lost, installed servers refuse further updates**, and `install.sh` has to be
  run by hand. If it leaks, make a new key and replace the secret and both files.

## Each release

1. Write a section `## vX.Y.Z` in `CHANGELOG.md` and see CI pass on `main`.
2. On GitHub: *Actions, release, Run workflow*, branch `main`, version: first `vX.Y.Z-rc.1`, then `vX.Y.Z`. The workflow makes the
   tag itself.

**Do not make a release on the Releases page.** It is empty and the latest at once: until its files are there, installing and
`fastlane update` answer 404 for everybody (this happened with v1.3.0). The job `hold` now turns it into a pre-release within
seconds, but the form is the right way.

The rest is automatic:

| Step | If it fails |
|---|---|
| preflight: version, changelog, key | it stops within seconds. A final version is never built without a signature |
| checks, build and test on amd64 and arm64 | nothing is published |
| release: SBOMs, SHA256SUMS, signature, provenance | — |
| published as a pre-release | `fastlane update` does not see it yet |
| verify on clean machines: checksums, provenance, install, update from v1.2.0, rollback | it stays a pre-release |
| latest | from now on `fastlane update` installs it |

A version with `-rc` never becomes the latest. To try one: `sudo fastlane update -version vX.Y.Z-rc.1`.
