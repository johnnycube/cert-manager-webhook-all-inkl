# Architecture

The webhook is a cert-manager DNS-01 solver for zones hosted at all-inkl.com.
cert-manager calls it to create the `_acme-challenge` TXT record for a
certificate order and to remove it afterwards; the webhook turns those calls
into KAS API requests.

## Components

- **`main.go`** — starts the webhook server from cert-manager's
  `pkg/acme/webhook/cmd`. That library serves the extension API with TLS on
  the port of `--secure-port` (8443 in the chart — unprivileged, so the
  non-root container needs no `NET_BIND_SERVICE`; the Service maps 443 to it),
  registers it under `GROUP_NAME` and dispatches challenges to the solver.
- **`internal/solver`** — the solver. `solver.go` implements `Present`, `CleanUp`
  and `Initialize`; `config.go` decodes the per-Issuer config; `client.go`
  creates and deletes TXT records through
  [kasapi](https://github.com/johnnycube/kasapi) and keeps one kasapi client
  per KAS login.
- **`deploy/helm`** — the chart: Deployment, Service, the `APIService` that
  makes the Kubernetes API server proxy `v1alpha1.<groupName>` to the webhook,
  the PKI for that connection (cert-manager `Issuer`/`Certificate`), RBAC —
  including a Role per namespace for the credential Secrets listed in
  `credentials` — and an optional PodDisruptionBudget.

## Data flow

1. A `Certificate` with a DNS-01 webhook solver makes cert-manager create a
   `ChallengeRequest` and send it through the Kubernetes API server to the
   webhook's `APIService`.
2. `Present` decodes the solver config from the request, reads the KAS login
   and password from the referenced Secret in the request's namespace and
   computes the record name relative to the resolved zone.
3. The client calls kasapi's `DNS.Ensure`, which lists the zone with
   `get_dns_settings` and sends `add_dns_settings` only when no TXT record
   with the same name and value exists — cert-manager may call `Present` more
   than once for a challenge. `Present` and `CleanUp` for one login run one at
   a time, so two identical calls cannot both find nothing and both add.
4. After validation cert-manager calls `CleanUp`, which repeats step 2, lists
   the zone and sends `delete_dns_settings` for each TXT record whose name
   *and* value match the challenge. A record that is already gone counts as
   deleted.

Each `Present` and `CleanUp` runs under a two-minute deadline
(`operationTimeout`) that covers the Secret reads and the KAS calls. The
Kubernetes API server, which proxies the call, stops waiting after about 60 s,
so cert-manager sees a slow call as a timeout and retries the challenge while
the webhook finishes the call. That is safe — `Present` and `CleanUp` are
idempotent and serialized per login, so the retry finds the record already
created or already gone. The deadline only ends a hung KAS request.

## Boundaries

- The webhook keeps no challenge state — every call carries what it needs, so
  a restart between `Present` and `CleanUp` is harmless. The only state is a
  kasapi client per KAS login: kasapi serializes calls and tracks the flood
  delay per client, and the session is reused instead of a handshake per
  call. The cache is keyed by login; a changed password (compared in constant
  time, held in memory like the client's own copy) replaces the client.
- Credentials live only in Kubernetes Secrets. The webhook reads them per call
  with its ServiceAccount and never logs them. The RBAC for that Secret comes
  from the chart's `credentials` value or is granted by hand (see the
  README).
- KAS session handling and flood-protection delays are kasapi's job. The
  webhook does not retry on its own; cert-manager retries a failed challenge.

## Decisions

- **Delete by name and value.** Concurrent orders for the same name (a wildcard
  and its apex) share `_acme-challenge`. Matching the value removes only this
  challenge's record.
- **Zone errors name the cause.** KAS answers `zone_not_found` when the
  resolved zone is not a registered domain of the account, typically a
  delegated subdomain. The error says so.
- **`kasapi` instead of a local KAS client.** Up to 0.3 the webhook carried KAS
  code copied from lego. The shared library is tested against a fake KAS server
  and is used by the Terraform provider as well.
- **Plain session auth.** Many KAS accounts have SHA-1 session auth disabled
  (`kas_auth_type_disabled`); the client uses `AuthPlain` over HTTPS.
