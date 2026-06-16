# Releasing

Releases are cut locally. GitHub Actions' built-in token can't push to the
separate `phrypy/homebrew-tap` repo, so the Homebrew formula step has to run
with a user-scoped token.

To cut a release:

```sh
git tag vX.Y.Z
GITHUB_TOKEN="$(gh auth token)" goreleaser release --clean
```

That builds the cross-platform binaries, publishes the GitHub release, and
updates the Homebrew formula in `phrypy/homebrew-tap`.

CI (`.github/workflows/ci.yml`) still runs fmt / vet / test / build on every
push and pull request.

> To move releases into CI later, add a fine-grained PAT with write access to
> `phrypy/homebrew-tap` as a repo secret and wire it into a release workflow's
> Homebrew step.
