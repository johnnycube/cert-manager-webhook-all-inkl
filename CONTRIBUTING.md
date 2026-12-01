# Contributing

Issues and pull requests are welcome. For a substantial change, open an issue
first.

## Setup

Go (the version in `go.mod`), Helm and [gitleaks](https://github.com/gitleaks/gitleaks).
`make tools` installs the pinned Go tools (golangci-lint, govulncheck,
gocover-cobertura). [prek](https://github.com/j178/prek) runs the git hooks:
`prek install`.

## Checks

`make check` is the definition of green: lint (Go, Helm chart, workflows),
tests with the race detector, coverage of at least 80 %, vulnerability, license
and secret scans, the build and `fleetlint check`. CI runs the same target.
`make help` lists all targets.

The cert-manager conformance suite needs envtest binaries and a real KAS
account and writes real DNS records — it is opt-in, see
[testdata/allinkl/README.md](testdata/allinkl/README.md). It runs by hand
before each release.

## Releases

Image and chart share one version: the chart's `version`, tagged
`v<version>`. On a clean, up-to-date `main`:

1. Bump `version` and `appVersion` in `deploy/helm/Chart.yaml`, the
   `--version` in the README, and turn `## [Unreleased]` in `CHANGELOG.md`
   into `## [<version>] - <date>`.
2. Run the conformance suite against a live KAS zone.
3. `make release CONFORMANCE=passed` runs `make check` and signs the tag;
   `git push origin v<version>` publishes the image and the chart, and
   `release.yaml` creates the GitHub Release from the CHANGELOG section once
   both are published.

## Pull requests

- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/)
  (`feat:`, `fix:`, `chore(deps):` …); the commit-msg hook checks them.
- New behaviour comes with a test against the kasapi fake server
  (`kasapitest`) and, for Kubernetes access, the client-go fake.
