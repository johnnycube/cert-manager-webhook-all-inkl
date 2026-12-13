---
title: Let's Encrypt wildcard certificate for a domain at all-inkl.com
seoTitle: Wildcard certificate for all-inkl.com domains
linkTitle: Getting started
weight: 10
description: From an empty cluster to a trusted wildcard certificate for a domain at all-inkl.com, with cert-manager, this webhook and Let's Encrypt, staging first.
---

cert-manager-webhook-all-inkl lets cert-manager prove to Let's Encrypt that a domain at all-inkl.com is yours. This page
goes from a cluster without cert-manager to a certificate for `example.org` and `*.example.org`. It takes about fifteen
minutes.

You need:

- a Kubernetes cluster, `kubectl` with cluster administrator rights, and [Helm](https://helm.sh/docs/intro/install/) 3.8
  or newer,
- a domain in the KAS, the panel of all-inkl.com, that also has its DNS there,
- the KAS login, such as `w0123456`, and its password. The account must not use two-factor authentication.

Replace `example.org`, `w0123456` and the mail address with your own.

## 1. Install cert-manager

Skip this if `kubectl get pods -n cert-manager` already shows it running.

```sh
helm install cert-manager oci://quay.io/jetstack/charts/cert-manager \
  --version v1.21.3 \
  --namespace cert-manager --create-namespace \
  --set crds.enabled=true --wait
```

## 2. Store the KAS login

The first line waits for the password and does not show it. This works in bash and zsh:

```sh
IFS= read -rs KAS_PASSWORD
printf %s "$KAS_PASSWORD" | kubectl create secret generic allinkl-credentials \
  --namespace cert-manager \
  --from-literal=username=w0123456 \
  --from-file=password=/dev/stdin
unset KAS_PASSWORD
```

## 3. Install the webhook

It may read no Secret until you name one. Save this as `values.yaml`:

```yaml
credentials:
  - namespace: cert-manager
    secretNames:
      - allinkl-credentials
```

```sh
helm install allinkl-webhook \
  oci://ghcr.io/johnnycube/charts/cert-manager-webhook-all-inkl \
  --version 1.1.0 \
  --namespace cert-manager --values values.yaml --wait
```

The cluster knows the webhook when this says `True`:

```console
$ kubectl get apiservice v1alpha1.acme.johanneskueber.com
NAME                               SERVICE                        AVAILABLE   AGE
v1alpha1.acme.johanneskueber.com   cert-manager/allinkl-webhook   True        14s
```

## 4. Create the issuers

Let's Encrypt has a staging server for tests. Its certificates are not trusted by browsers, and its limits are far
higher. A mistake against the production server can lock you out for hours, so begin with staging.

Save this as `issuers.yaml`:

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: allinkl-staging
spec:
  acme:
    email: you@example.org
    server: https://acme-staging-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: allinkl-staging-account-key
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
---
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

```console
$ kubectl apply -f issuers.yaml
clusterissuer.cert-manager.io/allinkl-staging created
clusterissuer.cert-manager.io/allinkl-issuer created
$ kubectl get clusterissuers
NAME              READY   AGE
allinkl-issuer    True    5s
allinkl-staging   True    5s
```

`READY` means that the registration with Let's Encrypt worked. The KAS login is not tried yet.

## 5. Order a certificate from staging

Save this as `certificate.yaml`. A wildcard does not cover the domain itself, so both names are in it:

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: wildcard-example-org
  namespace: default
spec:
  secretName: wildcard-example-org-tls
  dnsNames:
    - example.org
    - "*.example.org"
  issuerRef:
    name: allinkl-staging
    kind: ClusterIssuer
```

```sh
kubectl apply -f certificate.yaml
kubectl wait --for=condition=Ready certificate/wildcard-example-org --timeout=10m
```

This takes two to three minutes, because the two names are checked one after the other. `kubectl get challenges` in a
second terminal shows them. If it takes longer than ten minutes, the reason stands in the challenge:

```sh
kubectl get challenges -o custom-columns='DOMAIN:.spec.dnsName,REASON:.status.reason'
```

`not yet propagated` is normal for the first minutes. [Troubleshooting](/docs/troubleshooting) has all other messages.

## 6. Switch to production

Change `allinkl-staging` to `allinkl-issuer` in `certificate.yaml`, then apply the file and wait again. cert-manager sees
the other issuer and orders a new certificate into the same Secret:

```sh
kubectl apply -f certificate.yaml
kubectl wait --for=condition=Ready=False certificate/wildcard-example-org --timeout=1m
kubectl wait --for=condition=Ready certificate/wildcard-example-org --timeout=10m
```

```console
$ kubectl get secret wildcard-example-org-tls \
> -o jsonpath='{.data.tls\.crt}' | base64 -d | openssl x509 -noout -issuer -ext subjectAltName
issuer=C=US, O=Let's Encrypt, CN=YR1
X509v3 Subject Alternative Name:
    DNS:*.example.org, DNS:example.org
```

`CN` is the intermediate certificate that signed yours; its number varies. From staging it begins with `(STAGING)`, for
example `(STAGING) Dastardly Durum YR1`, and browsers do not trust it. The first line is an example with a name from
[Let's Encrypt's list](https://letsencrypt.org/certificates/), since the run for these docs used a test server.

## 7. Use the certificate

The Secret `wildcard-example-org-tls` has the keys `tls.crt` and `tls.key`, which an Ingress or a Gateway in the same
namespace takes as it is. cert-manager can also create the Certificate
[from an annotation on the Ingress](/docs/issuers#ingress-and-gateway). It renews it by itself, by default when a third
of the lifetime is left.
