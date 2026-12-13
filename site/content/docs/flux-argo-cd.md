---
title: Install the webhook with Flux or Argo CD
linkTitle: Flux and Argo CD
weight: 20
description: Manifests that install the cert-manager-webhook-all-inkl Helm chart from its OCI registry with Flux, including the signature check, or with Argo CD.
---

The chart of cert-manager-webhook-all-inkl lies in an OCI registry, and Flux and Argo CD both install it from there. The
Secret with the KAS login is not part of the chart; [create it](/docs/credentials) first, by the way you handle secrets
in your repository.

Install cert-manager before the webhook. The chart contains cert-manager's `Issuer` and `Certificate`, and without
these types in the cluster its installation fails.

## Flux

```yaml
apiVersion: source.toolkit.fluxcd.io/v1
kind: OCIRepository
metadata:
  name: cert-manager-webhook-all-inkl
  namespace: cert-manager
spec:
  interval: 1h
  url: oci://ghcr.io/johnnycube/charts/cert-manager-webhook-all-inkl
  ref:
    tag: 1.1.0
  layerSelector:
    mediaType: application/vnd.cncf.helm.chart.content.v1.tar+gzip
    operation: copy
  verify:
    provider: cosign
    matchOIDCIdentity:
      - issuer: ^https://token\.actions\.githubusercontent\.com$
        subject: ^https://github\.com/johnnycube/cert-manager-webhook-all-inkl/\.github/workflows/helm\.yaml@refs/tags/v
---
apiVersion: helm.toolkit.fluxcd.io/v2
kind: HelmRelease
metadata:
  name: allinkl-webhook
  namespace: cert-manager
spec:
  interval: 1h
  chartRef:
    kind: OCIRepository
    name: cert-manager-webhook-all-inkl
  values:
    credentials:
      - namespace: cert-manager
        secretNames:
          - allinkl-credentials
```

With `verify`, Flux installs a chart only if the release workflow of this repository signed it. The condition
`SourceVerified` shows the result:

```sh
kubectl -n cert-manager describe ocirepository cert-manager-webhook-all-inkl
```

If cert-manager is a HelmRelease as well, add it to `spec.dependsOn`. Then the webhook waits for it on a new cluster.

Issuers need more than that. A Flux Kustomization that applies the HelmRelease of cert-manager and a ClusterIssuer
together fails on a new cluster, because the type is unknown when the dry run looks at it. Put the issuers into a
Kustomization of their own that depends on the first one.

## Argo CD

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: allinkl-webhook
  namespace: argocd
spec:
  project: default
  source:
    repoURL: ghcr.io/johnnycube/charts
    chart: cert-manager-webhook-all-inkl
    targetRevision: 1.1.0
    helm:
      releaseName: allinkl-webhook
      valuesObject:
        credentials:
          - namespace: cert-manager
            secretNames:
              - allinkl-credentials
  destination:
    server: https://kubernetes.default.svc
    namespace: cert-manager
  syncPolicy:
    automated: {}
```

`repoURL` has no `oci://` in front. That is how Argo CD writes an OCI registry for Helm charts. In a setup that limits
the sources, add `ghcr.io/johnnycube/charts` to the project.

cert-manager adds its CA to the API service after the installation. Argo CD does not count that as a difference, so the
application stays `Synced` without `ignoreDifferences`.

## New versions

Raise `tag` in the OCIRepository or `targetRevision` in the Application. The image follows the chart, so there is no
second version to keep up to date. [Upgrade](/docs/upgrade) says what changed between the versions.
