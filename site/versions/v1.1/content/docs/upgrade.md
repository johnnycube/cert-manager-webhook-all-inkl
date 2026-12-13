---
title: Upgrade cert-manager-webhook-all-inkl
linkTitle: Upgrade
weight: 110
description: How to upgrade the all-inkl.com webhook for cert-manager, what changed in 0.5, 1.0 and 1.1, and how to move from the old chart name allinkl-webhook.
---

Upgrades of cert-manager-webhook-all-inkl are a `helm upgrade` with the new version. Read the section of each version
between yours and the new one first.

```sh
helm upgrade allinkl-webhook \
  oci://ghcr.io/johnnycube/charts/cert-manager-webhook-all-inkl --version 1.1.0 \
  --namespace cert-manager --values values.yaml
```

Chart and image have the same version: chart 1.1.0 runs image v1.1.0. The
[changelog](https://github.com/johnnycube/cert-manager-webhook-all-inkl/blob/main/CHANGELOG.md) has every release.

## What stays compatible

Since 1.0 the project follows [Semantic Versioning](https://semver.org/). Only a new major version may change:

- the solver config, `solverName` and the default `groupName`,
- names of chart values, or their removal,
- the names of the resources and the labels `app` and `release`,
- the oldest supported version of cert-manager and Kubernetes.

The format of the logs and the port and flags of the container are not part of this.

## Versions of cert-manager and Kubernetes

1.1.0 is built with the libraries of cert-manager 1.21 and Kubernetes 1.36. The chart needs the API `policy/v1` for its
PodDisruptionBudget, which means Kubernetes 1.21 or newer, and `cert-manager.io/v1`. Older versions are not tested. The
examples in these docs ran on Kubernetes 1.37 with cert-manager 1.21.3.

Run cert-manager 1.19.6, 1.20.3 or newer. In 1.18.0 to 1.19.5 and 1.20.0 to 1.20.2, users of a namespace can use the DNS
credentials of a ClusterIssuer past its rules: [CVE-2026-62290](/docs/security#who-can-get-a-certificate).

## To 1.1 from 1.0: the chart has a new name

The chart was called `allinkl-webhook` up to 1.0.0 and lay at `oci://ghcr.io/johnnycube/allinkl-webhook`. That address
gets no new versions. The new one is in the command above. Names, labels and values are the same, so Helm upgrades the
release in place.

Flux is different. It sees a chart with another name and by default uninstalls the release, then installs the new one.
Certificates and credentials survive that, but challenges wait until the webhook is back. To upgrade in place, keep the
name of the HelmRelease and add:

```yaml
spec:
  upgrade:
    chartNameChangeStrategy: InPlaceUpdate
```

In Argo CD, change `repoURL`, `chart` and `targetRevision` of the Application, and set `releaseName` to the old name of
the release if it was not set.

## To 1.0 from 0.5

- Remove `service:` from your values. `service.type` and `service.port` no longer exist, and the chart refuses unknown
  keys.
- Look through the `config` of your issuers. A field that the webhook does not know was ignored until 0.5 and now fails
  the challenge with [`unknown field`](/docs/troubleshooting#unknown-field).

## To 0.5 from 0.4

- The chart refuses unknown keys in the values since 0.5. Remove leftovers.
- `credentials` is new. If you wrote the [Role for the Secret](/docs/credentials#write-the-role-yourself) by hand, it
  goes on working. You can let the chart create it instead and delete yours.
- The container listens on port 8443 and no longer on 443. The Service still has 443. A
  [network policy](/docs/operations#network-policy) that names the port of the pod needs the new one.
