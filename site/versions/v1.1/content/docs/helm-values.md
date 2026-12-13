---
title: Helm values of the all-inkl.com webhook
linkTitle: Helm values
weight: 80
description: Every value of the Helm chart cert-manager-webhook-all-inkl with type, default and effect, from credentials and image to the PodDisruptionBudget.
---

The chart cert-manager-webhook-all-inkl works with its defaults except for one value: `credentials`, the Secrets that
the webhook may read. This page lists every value of chart {{< version >}}. `helm show values` prints the same file with
its comments:

```sh
helm show values \
  oci://ghcr.io/johnnycube/charts/cert-manager-webhook-all-inkl --version 1.1.0
```

The chart has a schema that rejects keys it does not know:

```text
Error: values don't meet the specifications of the schema(s) in the following chart(s):
cert-manager-webhook-all-inkl:
- at '': additional properties 'service' not allowed
```

## Values

| Value | Default | Effect |
|---|---|---|
| `credentials` | `[]` | Secrets the webhook may read, as entries of `namespace` and `secretNames`. Each namespace gets a Role with `get` on exactly these Secrets, and a RoleBinding. See [credentials](/docs/credentials) |
| `groupName` | `acme.johanneskueber.com` | The API group that the webhook registers in the cluster. Every Issuer repeats it. Change it only to run a second copy of the webhook in one cluster, which needs another release name too |
| `replicaCount` | `1` | Number of pods, 1 or more. From 2 on the chart adds a PodDisruptionBudget. See [replicas](/docs/operations#replicas) |
| `certManager.namespace` | `cert-manager` | Namespace of cert-manager's ServiceAccount, which gets the right to call the webhook |
| `certManager.serviceAccountName` | `cert-manager` | Name of that ServiceAccount. It follows the release name of cert-manager |
| `image.repository` | `ghcr.io/johnnycube/cert-manager-webhook-all-inkl` | The image without its tag, for a mirror of your own |
| `image.tag` | `""` | Empty means the version that belongs to the chart, `v1.1.0`. A digest goes behind the tag: `v1.1.0@sha256:…` |
| `image.pullPolicy` | `IfNotPresent` | `Always`, `IfNotPresent` or `Never` |
| `nameOverride` | `""` | Replaces `allinkl-webhook` in the resource names and in the label `app`. The label is part of the Deployment's selector, so this value cannot be changed on an existing release |
| `fullnameOverride` | `""` | Replaces the whole name of the resources. Without it they are named like the release if that contains `allinkl-webhook`, and `<release>-allinkl-webhook` otherwise |
| `resources.requests` | `{cpu: 10m, memory: 32Mi}` | Requests of the container |
| `resources.limits` | `{memory: 128Mi}` | Limits of the container. There is no CPU limit, because throttling would slow down the TLS handshakes with the API server |
| `nodeSelector` | `{}` | Labels of the nodes that may run the pod |
| `tolerations` | `[]` | Tolerations of the pod |
| `affinity` | `{}` | Affinity of the pod |
| `topologySpreadConstraints` | `[]` | How replicas spread over nodes or zones |
| `podDisruptionBudget.enabled` | `false` | Adds a PodDisruptionBudget for a single replica as well. With one replica and `minAvailable: 1` it blocks `kubectl drain` |
| `podDisruptionBudget.minAvailable` | `1` | Number or percentage of pods that stay up during a drain |
| `podDisruptionBudget.maxUnavailable` | not set | Used instead of `minAvailable` when it is set |
| `podSecurityContext` | [below](#security-contexts) | Security context of the pod |
| `containerSecurityContext` | [below](#security-contexts) | Security context of the container |

The chart has no value for environment variables, extra volumes, annotations or pull secrets of the pod.

## Security contexts

The defaults meet the `restricted` level of the
[Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/):

```yaml
podSecurityContext:
  runAsNonRoot: true
  runAsUser: 65532
  runAsGroup: 65532
  seccompProfile:
    type: RuntimeDefault
containerSecurityContext:
  allowPrivilegeEscalation: false
  readOnlyRootFilesystem: true
  capabilities:
    drop: ["ALL"]
```

## Names of the resources

With `fullname` for the name explained above, the chart creates:

| Kind | Name | Namespace |
|---|---|---|
| Deployment, Service, ServiceAccount | `fullname` | release |
| PodDisruptionBudget, if enabled | `fullname` | release |
| Issuer (cert-manager) | `fullname-selfsign`, `fullname-ca` | release |
| Certificate (cert-manager) | `fullname-ca`, `fullname-webhook-tls` | release |
| RoleBinding | `fullname:webhook-authentication-reader` | `kube-system` |
| Role, RoleBinding | `fullname:credentials-reader` | each namespace in `credentials` |
| ClusterRole | `fullname:domain-solver` | – |
| ClusterRoleBinding | `fullname:domain-solver`, `fullname:auth-delegator` | – |
| APIService | `v1alpha1.<groupName>` | – |

[Permissions](/docs/security#permissions) says what the roles are for. The Service is a ClusterIP on port 443, because
the Kubernetes API server always calls that port.
