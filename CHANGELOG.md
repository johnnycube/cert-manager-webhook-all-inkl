# Changelog

All notable changes to this project are documented here.
Format: Keep a Changelog. Versioning: Semantic Versioning. Entries up to 0.4.2
are taken from the GitHub release notes.

## [Unreleased]

## [1.1.0] - 2026-12-03

### Changed

- The chart is renamed from `allinkl-webhook` to
  `cert-manager-webhook-all-inkl` and published at
  `oci://ghcr.io/johnnycube/charts/cert-manager-webhook-all-inkl`, so its
  name says which webhook it is. Resource names, the selector labels and the
  container name stay `allinkl-webhook`-based, so an existing release upgrades
  in place with `helm upgrade` against the new chart URL; only the
  `helm.sh/chart` label changes. See the README's "Upgrading to 1.1".

### Deprecated

- `oci://ghcr.io/johnnycube/allinkl-webhook` stays at 1.0.0 and gets no new
  versions.

## [1.0.0] - 2026-12-01

The first stable release. The issuer config, `solverName`, the default
`groupName`, the chart values and the image tags follow semantic versioning
from here on; the README's Versioning section lists what counts as breaking.
The cert-manager DNS01 conformance suite passed against a live KAS zone.

### Breaking

- Chart values `service.type` and `service.port` are removed. The Service is a
  fixed ClusterIP on 443 — the APIService always dials 443, so any other port
  broke the webhook, and an extension API server needs no NodePort or
  LoadBalancer. The values schema rejects unknown keys: delete `service:` from
  your values before upgrading.
- The solver config is decoded strictly. An unknown or misspelled field in an
  Issuer's `webhook.config` fails the challenge with `unknown field "…"`
  instead of being ignored — check your Issuers for stray fields before
  upgrading.

### Added

- README sections on compatibility (built against cert-manager 1.21 and the
  Kubernetes 1.36 libraries; Kubernetes 1.21 or later), versioning — what
  counts as a breaking change from 1.0 on — upgrading to 1.0, and verifying
  image and chart with cosign.
- A GitHub Release is created for each tag once image and chart are
  published, from the tag's CHANGELOG section plus the cosign verify
  commands.
- Image tags `vX.Y` and `vX` follow the newest release of that line.

### Changed

- `latest` points to the newest release instead of the last build from
  `main`. Builds from `main` carry only `sha-<commit>` tags; the floating
  `main` tag is no longer published.
- The solver package moved to `internal/solver`. The module exports no Go
  API.
- `make release` requires `CONFORMANCE=passed` — the conformance suite runs
  against a live KAS zone before each release.
- The comment on the two-minute `operationTimeout` and the architecture notes
  explain how it relates to the API server's 60-second proxy timeout.

## [0.5.0] - 2026-11-29

### Added

- Chart value `credentials`: a list of `{namespace, secretNames}`. Each
  namespace gets a Role with `get` on exactly those Secrets and a RoleBinding
  to the webhook's ServiceAccount, so the credential RBAC no longer has to be
  applied by hand.
- Chart: default resource requests (10m CPU, 32Mi memory) and a 128Mi memory
  limit; a PodDisruptionBudget, rendered when `replicaCount` is above 1 or
  `podDisruptionBudget.enabled` is set; `topologySpreadConstraints`; a
  `values.schema.json`; install notes.
- The error for `zone_not_found` says that the resolved zone must be a
  registered domain of the KAS account.

### Changed

- The webhook keeps one KAS client per login instead of one per call. Calls
  for an account now share kasapi's serialization and flood-delay tracking and
  reuse the session. A changed password replaces the client.
- Built on kasapi v0.7.0. `Present` uses `DNS.Ensure` and is idempotent: an
  existing TXT record with the same name and value is kept instead of added a
  second time. `Present` and `CleanUp` for one login run one at a time, so
  concurrent identical calls do not create duplicates either.
- `CleanUp` treats a record that is already deleted as success.
- Each `Present` and `CleanUp` runs under a two-minute deadline instead of
  none.
- The container listens on 8443 (`--secure-port=8443`); the Service still
  exposes 443. The non-root container no longer depends on binding a
  privileged port.
- Chart resources carry the `app.kubernetes.io/*` labels. The Deployment
  selector is unchanged, so `helm upgrade` works in place.
- The values schema rejects unknown top-level keys — remove stale entries from
  your values before upgrading.

### Fixed

- README: broken cert-manager link, the Issuer example that did not match the
  ClusterIssuer the Certificate referenced, and the RBAC example, which lacked
  namespaces.

## [0.4.7] - 2026-11-20

### Fixed

- The chart is published only from a release tag, and the tag must match the
  chart version. Every push to main pushed the chart again under the version
  in Chart.yaml, so the digest of a released chart version changed with every
  later merge. 0.4.5 and 0.4.6 were rebuilt this way from unchanged chart
  files. Pin 0.4.7 or later when you pin the chart by digest.

### Changed

- No changes to the webhook code or the chart templates.

## [0.4.6] - 2026-11-20

### Security

- Built with Go 1.27.4, which fixes a crash of HTTP/1 servers caused by a
  header race in net/http's MaxBytesReader (GO-2026-6859, CVE-2026-97054).
  The webhook serves its API over net/http.
- OpenTelemetry SDK 1.47.0 (CVE-2026-128085, GHSA-q7gw-24fr-5p69): the
  attribute value length limit could be bypassed. A transitive dependency of
  the Kubernetes API server library.
- golang.org/x/crypto 0.59.0 (GO-2026-5932, the unmaintained openpgp
  package). A transitive dependency; the webhook does not compile the
  package in.

### Changed

- Dependency updates only. No changes to the webhook code.

## [0.4.5] - 2026-11-02

### Changed

- kasapi 0.6.0. The flood delay between KAS requests is read where KAS
  reports it, so the webhook waits what the server asks for instead of a
  fixed 2 s between calls; the HTTP client refuses redirects and takes the
  proxy settings of the environment; a malformed KAS response is reported by
  its shape, never its content. No changes to the webhook code; the test
  fixtures now return the plain ReturnInfo values a real response carries.

## [0.4.4] - 2026-10-21

### Security

- Built with Go 1.26.10, which distrusts compromised intermediate certificates
  in crypto/x509 (GO-2026-6809, CVE-2026-111943).
- cel-go 0.30.0 (GO-2026-6094) and etcd client/pkg 3.6.14 (GO-2026-6107).
  Both are transitive dependencies of the Kubernetes libraries; the webhook
  does not call the affected code.

### Changed

- kasapi 0.3.4 and cert-manager 1.21.2. No changes to the webhook code.

## [0.4.3] - 2026-10-14

### Changed

- kasapi 0.3.3.
- `Present` and `CleanUp` share one path that reads the config, the
  credentials and the record name. Errors carry one `allinkl:` prefix instead
  of two. `github.com/pkg/errors` is no longer a dependency.

### Security

- The image is signed with cosign (keyless) by digest and carries an SBOM and
  a SLSA provenance attestation. The Helm chart is signed by digest.
- The Dockerfile pins the Go build image by digest.

## [0.4.2] - 2026-10-14

### Security

- Built with Go 1.26.9 (standard library fixes for net/http, crypto/tls and
  html/template) and golang.org/x/net 0.60.0 (HTTP/2 server fixes).

### Changed

- kasapi 0.3.2, which includes the kasapi 0.3.1 bump that missed 0.4.1.
- docker/dockerfile 1.28. No changes to the webhook code.

## [0.4.1] - 2026-09-29

### Changed

- Dependency and base image refresh: grpc 1.83.2, cel-go 0.29.0,
  OpenTelemetry 1.45.0 and updated distroless base image digests. No changes
  to the webhook code.

## [0.4.0] - 2026-07-20

### Changed

- The KAS API calls go through the [kasapi](https://github.com/johnnycube/kasapi)
  module instead of code copied from lego.
- Dependency updates.

## [0.3.0] - 2025-10-24

### Changed

- No stateful KAS client management: cleanup uses the request cert-manager
  sends instead of a stored reference.

## [0.2.0] - 2025-10-20

### Changed

- Dependency updates: actions/checkout v5, docker/dockerfile 1.19,
  cert-manager 1.19.1; dependencies pinned.

## [0.1.0] - 2025-10-18

### Added

- First working release: normal domains, wildcards and sub-subdomains.

[Unreleased]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.5.0...v1.0.0
[0.5.0]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.4.7...v0.5.0
[0.4.7]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.4.6...v0.4.7
[0.4.6]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.4.5...v0.4.6
[0.4.5]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.4.4...v0.4.5
[0.4.4]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.4.3...v0.4.4
[0.4.3]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.4.2...v0.4.3
[0.4.2]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.4.1...v0.4.2
[0.4.1]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/johnnycube/cert-manager-webhook-all-inkl/releases/tag/v0.1.0
