---
title: Issuer and ClusterIssuer for all-inkl.com
linkTitle: Issuers
weight: 40
description: The DNS-01 webhook solver config for all-inkl.com field by field, with examples for a ClusterIssuer, a namespaced Issuer, several KAS accounts and an Ingress.
---

An issuer uses cert-manager-webhook-all-inkl through a `dns01` solver of the type `webhook`. The solver names the
webhook and the Secret with the KAS login. A ClusterIssuer serves the whole cluster, an Issuer one namespace.

## The solver

```yaml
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

| Field | Value |
|---|---|
| `groupName` | `acme.johanneskueber.com`, unless you changed the chart value [`groupName`](/docs/helm-values) |
| `solverName` | always `allinkl` |
| `config.usernameKeySecretRef.name` | name of the Secret with the KAS login |
| `config.usernameKeySecretRef.key` | key in that Secret, for example `username` |
| `config.passwordKeySecretRef.name` | name of the Secret with the password; it may be the same one |
| `config.passwordKeySecretRef.key` | key in that Secret, for example `password` |

All of them are required. `config` has no other fields, and the webhook refuses a field it does not know instead of
ignoring it. So there is none for the zone, which [cert-manager finds out](/docs/zones), none for the namespace of the
Secret, which [follows from the kind of issuer](/docs/credentials#which-namespace), and none for a TTL, which the KAS
API does not have.

cert-manager stores the solver without looking into `config`. A mistake there shows up with the first certificate, not
when you apply the issuer. `READY` in `kubectl get clusterissuer` tells you only that the registration with the ACME
server worked.

## ClusterIssuer

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: allinkl-issuer
spec:
  acme:
    email: you@example.org
    server: https://acme-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: allinkl-issuer-account-key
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

`privateKeySecretRef` is the key of your ACME account. cert-manager creates it, and it has nothing to do with the KAS.
Any ACME server that validates DNS-01 works in `server`.

## Issuer for one namespace

Change the kind and add the namespace; everything below `spec` stays the same. The Secret has to be in that namespace
too, and the chart value [`credentials`](/docs/credentials#let-the-webhook-read-it) needs an entry for it.

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: allinkl-issuer
  namespace: team-a
```

A Certificate refers to it with `issuerRef.kind: Issuer`, which is also the default.

## Several KAS accounts

One installation of the webhook serves any number of KAS logins. Give each account a Secret and a solver of its own, and
let `selector.dnsZones` decide:

```yaml
solvers:
  - selector:
      dnsZones:
        - example.org
    dns01:
      webhook:
        groupName: acme.johanneskueber.com
        solverName: allinkl
        config:
          usernameKeySecretRef: { name: allinkl-credentials, key: username }
          passwordKeySecretRef: { name: allinkl-credentials, key: password }
  - selector:
      dnsZones:
        - example.net
    dns01:
      webhook:
        groupName: acme.johanneskueber.com
        solverName: allinkl
        config:
          usernameKeySecretRef: { name: allinkl-shop, key: username }
          passwordKeySecretRef: { name: allinkl-shop, key: password }
```

A selector also matches the names below its zone, and the longest match wins. One certificate can have names from both
accounts. Add both Secrets to `credentials`.

The same selectors separate all-inkl.com from other providers: a solver for Route 53 or an `http01` solver can stand in
the same list. A name that no selector matches gets no challenge, and the order stays `pending` with the event
`no configured challenge solvers can be used for this challenge`.

## Ingress and Gateway

You do not have to write the Certificate yourself. cert-manager creates one for an Ingress with an annotation that names
the issuer:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: website
  annotations:
    cert-manager.io/cluster-issuer: allinkl-issuer
spec:
  tls:
    - hosts: ["*.example.org"]
      secretName: wildcard-example-org-tls
  rules:
    - host: www.example.org
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: website
                port:
                  number: 80
```

For an Issuer the annotation is `cert-manager.io/issuer`. A Gateway takes the same annotations, and cert-manager reads
the names from its listeners:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: web
  annotations:
    cert-manager.io/cluster-issuer: allinkl-issuer
spec:
  gatewayClassName: your-gateway-class
  listeners:
    - name: https
      protocol: HTTPS
      port: 443
      hostname: "*.example.org"
      tls:
        certificateRefs:
          - name: wildcard-example-org-tls
```

cert-manager ignores Gateways until you switch the support on, in 1.21 with the value `config.gatewayAPI.enabled: true`
of its own chart. Its [page about Gateways](https://cert-manager.io/docs/usage/gateway/) has the details.
