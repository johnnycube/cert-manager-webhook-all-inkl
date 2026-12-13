---
title: Signatures and permissions of the webhook
linkTitle: Security
weight: 100
description: Verify image and Helm chart of cert-manager-webhook-all-inkl with cosign, read SBOM and provenance, and see every permission that the chart grants.
---

Image and chart of cert-manager-webhook-all-inkl are signed by the release workflow on GitHub, without a key that could
leak. In the cluster the webhook may read the Secrets you list, and nothing else of yours.

## Verify image and chart

With [cosign](https://docs.sigstore.dev/cosign/system_config/installation/):

```sh
version=1.1.0
workflows=https://github.com/johnnycube/cert-manager-webhook-all-inkl/.github/workflows

cosign verify "ghcr.io/johnnycube/cert-manager-webhook-all-inkl:v$version" \
  --certificate-identity "$workflows/docker.yaml@refs/tags/v$version" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com

cosign verify "ghcr.io/johnnycube/charts/cert-manager-webhook-all-inkl:$version" \
  --certificate-identity "$workflows/helm.yaml@refs/tags/v$version" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

The tag of the image starts with `v`, the one of the chart does not. cosign lists what it checked and prints the digest:

```text
The following checks were performed on each of these signatures:
  - The cosign claims were validated
  - Existence of the claims in the transparency log was verified offline
  - The code-signing certificate was verified using trusted certificate authority certificates
```

The identity ties the signature to the workflow file and the tag, so an image from another branch or repository does not
pass. Images are signed since 0.4.3.

Flux verifies the chart on each update if you tell it to; [the example](/docs/flux-argo-cd#flux) does.

## SBOM and provenance

Both are attached to the image. The [GitHub CLI](https://cli.github.com/) checks the provenance:

```sh
gh attestation verify \
  oci://ghcr.io/johnnycube/cert-manager-webhook-all-inkl:v1.1.0 \
  --repo johnnycube/cert-manager-webhook-all-inkl
```

Docker prints the SBOM in SPDX format:

```sh
docker buildx imagetools inspect \
  ghcr.io/johnnycube/cert-manager-webhook-all-inkl:v1.1.0 \
  --format '{{ json (index .SBOM "linux/amd64").SPDX }}'
```

## Tags and digests

`v1.1.0` is one release. `v1.1` and `v1` move to the newest release of their line, and `latest` to the newest of all.
The chart uses the exact version. To pin the digest as well, set `image.tag` to `v1.1.0@sha256:…` with the digest that
cosign printed. The image exists for amd64 and arm64.

## Permissions

| Who | May | Where | Why |
|---|---|---|---|
| the webhook | `get` the Secrets in `credentials` | their namespaces | KAS login |
| the webhook | read the ConfigMap `extension-apiserver-authentication` | `kube-system` | to recognize calls that come from the API server |
| the webhook | ask the API server to check tokens and permissions (`system:auth-delegator`) | cluster | to refuse callers without the right |
| cert-manager | `create` in the API group `acme.johanneskueber.com` | cluster | to send challenges |

The chart gives the last right only to the ServiceAccount of cert-manager, and the roles that come with Kubernetes do not
contain it, apart from `cluster-admin`. Keep it that way. Who has it can have the webhook write any TXT record into the
zones of the KAS login, also SPF, DKIM and DMARC, and delete any TXT record whose name and value they know. Every TXT
record is public in the DNS.

## Who can get a certificate

Anyone who may create one of these in any namespace can get a certificate from a ClusterIssuer, for every name in the
KAS account:

- a `Certificate` or a `CertificateRequest`,
- an `Ingress`, through an [annotation](/docs/issuers#ingress-and-gateway), and a `Gateway`, if you switched that on.

The built-in role `edit` contains the first three. To limit the names, keep the ClusterIssuer and add a policy:
cert-manager's [approver-policy](https://cert-manager.io/docs/policy/approval/approver-policy/) decides for each request
which names it may have. It was not tested with this webhook.

An Issuer in the namespace of a team is no limit by itself. Its Secret with the KAS login lies in that namespace, where
`edit` may read it, and a ClusterIssuer beside it remains open to the team. It fits only if both are true: the login is
a KAS subaccount that holds nothing but the domains of this team, and there is no ClusterIssuer for the other domains.

Do not grant `create` on `challenges`, or `create`, `update` or `patch` on `orders`, in the API group `acme.cert-manager.io`.
cert-manager makes these objects itself. Who can create a Challenge chooses its solver and its name, past the selectors
of the issuer. In cert-manager 1.18.0 to 1.19.5 and 1.20.0 to 1.20.2, `edit` contained that right and nothing checked the
solver:
[CVE-2026-62290](https://github.com/cert-manager/cert-manager/security/advisories/GHSA-8rvj-mm4h-c258). Use 1.19.6, 1.20.3
or newer.

## The pod

The container runs as user 65532 with a read-only file system, without capabilities and without a shell. Its image has
the program and the CA certificates in it, on a distroless base. It meets the `restricted` Pod Security Standard.

It connects to the Kubernetes API and to `https://kasapi.kasserver.com`, with TLS 1.2 or newer, and does not follow
redirects there. The KAS password stays in memory and appears neither in the logs nor in error messages.

## Report a vulnerability

Use the button "Report a vulnerability" in the
[security tab](https://github.com/johnnycube/cert-manager-webhook-all-inkl/security) of the repository, or write to
`security@johanneskueber.com`. The latest release is the supported one.
