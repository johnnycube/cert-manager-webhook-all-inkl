---
title: cert-manager-webhook-all-inkl
statement: Let's Encrypt certificates in Kubernetes for domains at all-inkl.com
lead: >-
  cert-manager-webhook-all-inkl is a DNS-01 webhook for [cert-manager](https://cert-manager.io/). It writes the TXT record
  that proves a domain is yours, and deletes it after the check. That is how you get a wildcard certificate.
actions:
  - { text: Get started, link: /docs/getting-started }
  - { text: Configure an issuer, link: /docs/issuers }
record: cert
---

## Install it

You need a cluster with cert-manager, and the KAS login of the domain. Put the login into a Secret, then install the
chart and tell it which Secret it may read:

```sh
helm install allinkl-webhook \
  oci://ghcr.io/johnnycube/charts/cert-manager-webhook-all-inkl --version 1.1.0 \
  --namespace cert-manager \
  --set 'credentials[0].namespace=cert-manager' \
  --set 'credentials[0].secretNames={allinkl-credentials}'
```

The issuer connects the two. This one uses the staging server of Let's Encrypt, which is the right one for a first try:

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: allinkl-issuer
spec:
  acme:
    email: you@example.org
    server: https://acme-staging-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: allinkl-issuer-account-key
    solvers:
      - dns01:
          webhook:
            groupName: acme.johanneskueber.com
            solverName: allinkl
            config:
              usernameKeySecretRef: { name: allinkl-credentials, key: username }
              passwordKeySecretRef: { name: allinkl-credentials, key: password }
```

[Getting started](/docs/getting-started) goes through it from an empty cluster to a trusted certificate. There are
manifests for [Flux and Argo CD](/docs/flux-argo-cd).

## What it does

- It deletes only the record of its own challenge and leaves every other record of the zone alone.
- One installation serves [several KAS accounts](/docs/issuers#several-kas-accounts).
- It can get certificates for [a domain with another DNS provider](/docs/zones#a-domain-with-another-dns-provider), with
  one CNAME at that provider.
- The chart grants `get` on the Secrets you name and no wider access to Secrets. Image and chart are
  [signed](/docs/security).

## What it does not do

- It runs only in a Kubernetes cluster with cert-manager. For a single server, use certbot with the hooks of
  [kascli](https://allinkl.johanneskueber.com/kasapi/docs/tls/).
- It writes no A, CNAME or other records for your services. That is what
  [external-dns](https://allinkl.johanneskueber.com/external-dns/) does.
- It does not install the certificate on a website that all-inkl.com hosts. Switch on Let's Encrypt in the KAS there.

## Limits

- A KAS account with two-factor authentication does not work.
- A certificate takes one to three minutes, most of which are [fixed waits](/docs/challenge) of cert-manager and the
  KAS API.
