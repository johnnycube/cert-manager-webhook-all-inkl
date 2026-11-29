# cert-manager-webhook-all-inkl
A [cert-manager](https://cert-manager.io/) [webhook](https://cert-manager.io/docs/concepts/webhook/) for [all-inkl.com](https://all-inkl.com/) hosting

The library is based on the [official example](https://github.com/cert-manager/webhook-example) from cert-manager.

## How to use

The webhook is meant to be run on a kubernetes cluster. It uses kubernetes apis to register a webhook and will not work without.

### Deploy with Helm

An OCI helm chart is published as part of the [ghcr packages](https://github.com/johnnycube/cert-manager-webhook-all-inkl/pkgs/container/allinkl-webhook)

To install use your favourite helm tool:

```bash
helm install allinkl-webhook oci://ghcr.io/johnnycube/allinkl-webhook --version 0.5.0
```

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

Cert manager can automate the creation of certificates when used in conjuntion with the [Gateway API](https://gateway-api.sigs.k8s.io/). To use this feature your gateway needs to be annotated with a cert-manager specific annotation. Also don't forget to activate the [gateway API support](https://cert-manager.io/docs/usage/gateway/) of cert-manager - deactivated by default on older versions.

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
  gatewayClassName: traefik # adept to your gwc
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

## Road to 1.0

* [x] Add (unit) tests
* [x] Ensure that the cert-manager testsuite is running
* [x] Proper documentation / README.md
* [x] Describe solution RBAC for ServiceAccount in Helm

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
