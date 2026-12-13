# cert-manager-webhook-all-inkl

Documentation: <https://allinkl.johanneskueber.com/cert-manager/>

A [cert-manager](https://cert-manager.io/) DNS-01
[webhook solver](https://cert-manager.io/docs/configuration/acme/dns01/webhook/)
for zones hosted at [all-inkl.com](https://all-inkl.com/). It creates the
`_acme-challenge` TXT records through the KAS API and removes them after
validation. It is based on cert-manager's
[webhook example](https://github.com/cert-manager/webhook-example).

## How to use

The webhook runs in a Kubernetes cluster next to cert-manager — it registers
as an extension API server and does not work outside a cluster.

### Deploy with Helm

The chart is published as an OCI artifact on
[ghcr.io](https://github.com/johnnycube/cert-manager-webhook-all-inkl/pkgs/container/charts%2Fcert-manager-webhook-all-inkl):

```bash
helm install allinkl-webhook oci://ghcr.io/johnnycube/charts/cert-manager-webhook-all-inkl --version 1.1.0
```

Up to 1.0.0 the chart was published as
`oci://ghcr.io/johnnycube/allinkl-webhook`. That package gets no new
versions; see [Upgrading to 1.1](#upgrading-to-11) to move an existing
release.

### Verify the image and the chart

Image and chart are signed with cosign (keyless, GitHub OIDC) by the release
workflow of the tag:

```bash
cosign verify ghcr.io/johnnycube/cert-manager-webhook-all-inkl:v1.1.0 \
  --certificate-identity 'https://github.com/johnnycube/cert-manager-webhook-all-inkl/.github/workflows/docker.yaml@refs/tags/v1.1.0' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com

cosign verify ghcr.io/johnnycube/charts/cert-manager-webhook-all-inkl:1.1.0 \
  --certificate-identity 'https://github.com/johnnycube/cert-manager-webhook-all-inkl/.github/workflows/helm.yaml@refs/tags/v1.1.0' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

The image tags are `vX.Y.Z`, the floating `vX.Y` and `vX`, and `latest` for
the newest release. Builds from `main` carry only `sha-<commit>` tags.

### Create (Cluster-) Issuer and Certificate

The example uses a `ClusterIssuer`. The webhook reads the credentials Secret
from the cluster resource namespace of cert-manager — `cert-manager` by
default. For a namespaced `Issuer`, the Secret lives in the Issuer's namespace
instead. Either way the webhook's ServiceAccount must be allowed to read it,
see [RBAC](#rbac).

```yaml
---
apiVersion: v1
kind: Secret
metadata:
  name: allinkl-credentials
  namespace: cert-manager
stringData:
  username: w0123456
  password: your-kas-password
---
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: allinkl-issuer
spec:
  acme:
    email: test@example.com # Change to your letsencrypt email
    server: https://acme-staging-v02.api.letsencrypt.org/directory # Change for productive
    privateKeySecretRef:
      name: allinkl-webhook-account-key
    solvers:
      - dns01:
          webhook:
            groupName: acme.johanneskueber.com
            solverName: allinkl
            config:
              usernameKeySecretRef:
                name: allinkl-credentials
                key: username
              passwordKeySecretRef:
                name: allinkl-credentials
                key: password
```

Username and password are the credentials for your [KAS](https://kas.all-inkl.com/) login.

The resolved zone must be a domain registered in that KAS account — KAS
manages DNS per registered domain, so a delegated subdomain zone fails with
`zone_not_found`.

A Certificate referencing the issuer:

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: example-com-tls
  namespace: default
spec:
  secretName: example-com-tls
  dnsNames:
    - example.com
  issuerRef:
    name: allinkl-issuer
    kind: ClusterIssuer # Issuer for a namespaced issuer in the same namespace
```

## RBAC

The webhook reads the KAS credentials with its own ServiceAccount and needs
`get` on exactly that Secret. The chart grants it per namespace through the
`credentials` value — one Role limited to the named Secrets and one
RoleBinding per namespace:

```yaml
# values.yaml
credentials:
  - namespace: cert-manager # ClusterIssuer: the cluster resource namespace
    secretNames:
      - allinkl-credentials
  - namespace: team-a # Issuer in namespace team-a
    secretNames:
      - allinkl-credentials
```

To grant it by hand instead, create the Role and RoleBinding in the Secret's
namespace and bind them to the webhook's ServiceAccount in the release
namespace (named after the release, `allinkl-webhook` above):

```yaml
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: allinkl-webhook:credentials-reader
  namespace: cert-manager # namespace of the Secret
rules:
  - apiGroups: [""]
    resources: ["secrets"]
    resourceNames: ["allinkl-credentials"]
    verbs: ["get"] # no list/watch: only the named Secret is readable
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: allinkl-webhook:credentials-reader
  namespace: cert-manager # namespace of the Secret
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: allinkl-webhook:credentials-reader
subjects:
  - kind: ServiceAccount
    name: allinkl-webhook
    namespace: cert-manager # namespace of the Helm release
```

## Use with Ingress / Gateway API

cert-manager creates certificates for annotated
[Gateway API](https://gateway-api.sigs.k8s.io/) Gateways — and for Ingresses
the same way. The annotation names the issuer; cert-manager's
[Gateway support](https://cert-manager.io/docs/usage/gateway/) must be
enabled, which older cert-manager versions do not do by default.

```yaml
---
# Gateway for *.example.com
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: gw-example
  namespace: default
  annotations:
    cert-manager.io/cluster-issuer: allinkl-issuer # or Issuer with annotation: cert-manager.io/issuer
spec:
  gatewayClassName: traefik # your GatewayClass
  listeners:
    - name: https
      protocol: HTTPS
      port: 443
      hostname: "*.example.com"
      tls:
        mode: Terminate
        certificateRefs:
          - kind: Secret
            name: wildcard-example-com-tls
            namespace: default
      allowedRoutes:
        namespaces:
          from: All
```

## Compatibility

Built and tested against cert-manager 1.21 and the Kubernetes 1.36 client
libraries (`k8s.io/* v0.36`). The chart uses only GA APIs — the newest is
`policy/v1` for the PodDisruptionBudget, so Kubernetes 1.21 or later — and
cert-manager's `cert-manager.io/v1` for the webhook's serving certificate.
The chart sets no `kubeVersion`; older clusters are not tested.

The cert-manager conformance suite runs against a live KAS zone before each
release, see [testdata/allinkl/README.md](testdata/allinkl/README.md). The
webhook has run in production since 0.x.

## Versioning

Releases follow [Semantic Versioning](https://semver.org/). Image and chart
share one version: chart `1.2.3` deploys image `v1.2.3`, and the Git tag is
`v1.2.3`. A major release is needed for any of these:

- **Solver config** — the field names `usernameKeySecretRef` and
  `passwordKeySecretRef` and the strict decoding of them.
- **Solver identity** — `solverName: allinkl` and the default `groupName`
  `acme.johanneskueber.com`. Issuers reference both.
- **Chart values** — removing or renaming a key. New keys are additions.
- **Resource names** — the names the chart generates from the release name,
  including the serving certificate (`<fullname>-webhook-tls`) and the CA
  (`<fullname>-ca`).
- **Selector labels** — `app` and `release`. The Deployment selector is
  immutable, so a change breaks `helm upgrade`.
- **Supported versions** — raising the cert-manager or Kubernetes floor above.

Not covered: the Go packages (all under `internal/`), the log format, and the
container's internal port and flags — the chart sets those.

## Upgrading to 1.1

The chart is renamed from `allinkl-webhook` to `cert-manager-webhook-all-inkl`
and moved to `oci://ghcr.io/johnnycube/charts/cert-manager-webhook-all-inkl`,
so that its name says which webhook it is. Resource names, selector labels and
values are unchanged, so an existing release upgrades in place — only the
chart reference changes:

```bash
helm upgrade allinkl-webhook oci://ghcr.io/johnnycube/charts/cert-manager-webhook-all-inkl \
  --version 1.1.0 -n cert-manager -f your-values.yaml
```

Point Argo CD or Renovate at the new chart URL the same way. The old
`allinkl-webhook` package stays at 1.0.0 and gets no new versions.

**Flux** treats a changed chart name as a reason to reinstall: by default the
helm-controller uninstalls the release and installs it again, and the same
happens when you rename the `HelmRelease` object. Nothing is lost — resource
names stay the same, and the webhook's CA and serving certificate are issued
again if cert-manager removed their Secrets — but DNS-01 challenges cannot be
solved until the webhook is back. To upgrade in place
instead, keep the `HelmRelease` name and set:

```yaml
spec:
  upgrade:
    chartNameChangeStrategy: InPlaceUpdate
```

## Upgrading to 1.0

Two changes can stop an upgrade from 0.5:

- **`service.type` and `service.port` are gone.** The Service is a fixed
  ClusterIP on 443 — the APIService always dials 443, so any other port broke
  the webhook. The values schema rejects unknown keys: delete the `service:`
  block from your values before `helm upgrade`.
- **The solver config is decoded strictly.** An unknown or misspelled field
  in an Issuer's `webhook.config` now fails the challenge with
  `unknown field "…"` instead of being ignored. Check your Issuers for stray
  fields before upgrading.

## Attributions

This project includes code derived from [cert-manager/webhook-example](https://github.com/cert-manager/webhook-example) (Apache v2).<br />
KAS API access is provided by [johnnycube/kasapi](https://github.com/johnnycube/kasapi) (Apache v2).<br />
See `THIRD_PARTY_NOTICES.md`.

## Contributions

See [CONTRIBUTING.md](CONTRIBUTING.md) for setup, `make check` and the commit
convention, and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for how the
webhook works. Security reports go through [SECURITY.md](SECURITY.md).

## License

```
MIT License

Copyright (c) 2025 Johannes Küber

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
