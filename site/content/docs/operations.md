---
title: Logs, metrics, replicas and network policy
linkTitle: Operation
weight: 90
description: Logs, health and metrics of cert-manager-webhook-all-inkl, when a second replica helps, what its network policy must allow, and how to uninstall it.
---

cert-manager-webhook-all-inkl is one small Deployment without storage. It works while a certificate is issued or renewed
and is idle the rest of the time. If it is down, existing certificates are not affected, and cert-manager repeats
failed challenges until it is back.

The commands on this page assume the release `allinkl-webhook` in the namespace `cert-manager`.

## Is it running

Kubernetes shows the webhook as an API service:

```console
$ kubectl get apiservice v1alpha1.acme.johanneskueber.com
NAME                               SERVICE                        AVAILABLE   AGE
v1alpha1.acme.johanneskueber.com   cert-manager/allinkl-webhook   True        5m
```

`True` means that the API server reaches the pod and trusts its certificate. `kubectl get apiservices` is also the place
to look when `kubectl` as a whole complains about `acme.johanneskueber.com/v1alpha1`: an API service without a pod
disturbs discovery and can hold up the deletion of namespaces.

## Logs

```sh
kubectl -n cert-manager logs deploy/allinkl-webhook
```

A complete challenge leaves these lines:

```text
I1213 00:33:31.227237       1 solver.go:85] "presenting DNS-01 challenge" fqdn="_acme-challenge.shop.example.org." zone="example.org."
I1213 00:33:31.230794       1 client.go:130] "ensuring DNS TXT record" zone="example.org." name="_acme-challenge.shop"
I1213 00:34:45.260644       1 solver.go:107] "cleaning up DNS-01 challenge" fqdn="_acme-challenge.shop.example.org." zone="example.org."
I1213 00:34:45.264254       1 client.go:157] "deleting DNS TXT record" zone="example.org." name="_acme-challenge.shop"
```

cert-manager may ask for the cleanup a second time. That finds nothing left to delete.

Errors begin with `E` and carry the same text as the [challenge](/docs/troubleshooting). The log names the KAS
login when its password has changed, and never the password. There is no setting for the log level. The format can change with any release.

## Metrics

The port of the webhook serves `/metrics` in the Prometheus format. These are the metrics that every Kubernetes API
server built with the same library has, among them requests, latencies and memory. None of them counts calls to the KAS
API, and a failed challenge is a request with the code 201 there as well, because the error travels inside the answer.

For an alert, use cert-manager's own metric `certmanager_certificate_ready_status`. It also covers the certificates that
fail for another reason.

To scrape the webhook anyway, the client needs a token that may `get` the path `/metrics`; without one the answer is 403.

## Replicas

One replica is enough. A challenge that meets a restart is repeated.

Two replicas bridge the drain of a node. Set `replicaCount: 2`, and the chart adds a PodDisruptionBudget. Each pod then
has its own queue for the KAS API and its own idea of the pause between calls, so calls for the same account can collide
and have to be repeated. Two simultaneous attempts at the same challenge can leave the record twice; the cleanup removes
both.

## Network policy

In a namespace that denies traffic by default, the webhook needs this:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allinkl-webhook
  namespace: cert-manager
spec:
  podSelector:
    matchLabels:
      app: allinkl-webhook
      release: allinkl-webhook
  policyTypes: [Ingress, Egress]
  ingress:
    - ports:
        - port: 8443
  egress:
    - ports:
        - { port: 53, protocol: UDP }
        - { port: 53, protocol: TCP }
        - port: 443
        - port: 6443
```

The caller on port 8443 is the Kubernetes API server. Its address depends on the cluster, so the rule names no source.
The pod itself calls the API server, on 443 or 6443 depending on where the network plugin looks, and
`kasapi.kasserver.com` on 443. A plugin that filters by host name, such as Cilium, can limit 443 to these two.

The webhook honors `HTTPS_PROXY` and `NO_PROXY`, as every Go program with the standard HTTP client does. The chart has no
value for environment variables, so a cluster that reaches the internet only through a proxy needs a patch of the
Deployment, for example with Kustomize or Helm's `--post-renderer`.

## The webhook's own certificate

The API server talks to the webhook over TLS. The chart has cert-manager create a small CA for this, valid for five
years, and a certificate for the Service, valid for one. cert-manager renews both, and the webhook loads the new
certificate without a restart. They have nothing to do with the certificates of your domains.

## Uninstall

```sh
helm uninstall allinkl-webhook --namespace cert-manager
```

Look for open challenges first, with `kubectl get challenges -A`, and wait until they are finished. One that is left
over cannot be cleaned up without the webhook: it stays in deletion, and a namespace with such a challenge hangs in
`Terminating`. To get out of that, install the webhook again with the same values. It removes the records, and the
challenges and the namespace disappear. Then uninstall it again.

Issuers, certificates and your credentials stay, as do the Secrets `allinkl-webhook-ca` and
`allinkl-webhook-webhook-tls`, which cert-manager made. Renewals fail from then on, until the issuers use another
solver.
