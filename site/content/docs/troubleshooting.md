---
title: Troubleshoot DNS-01 at all-inkl.com
linkTitle: Troubleshooting
weight: 120
description: Error messages of cert-manager and the all-inkl.com webhook, such as zone_not_found, kas_login_incorrect, not yet propagated and forbidden, with the fix.
---

When a certificate does not become ready, the reason stands in its `Challenge`. cert-manager-webhook-all-inkl hands its
errors to cert-manager, and cert-manager writes them there. The headings on this page are these messages.

## Find the message

```sh
kubectl get challenges -A -o custom-columns='NAMESPACE:.metadata.namespace,DOMAIN:.spec.dnsName,REASON:.status.reason'
```

If there is no challenge, look one level up: `kubectl describe` the `Order`, then the `CertificateRequest`, then the
`Certificate`. The webhook's own
[log](/docs/operations#logs) has the message too.

A challenge without a reason is not stuck. `kubectl get challenge NAME -o jsonpath='{.status.processing}'` tells two
cases apart:

- `true`: cert-manager works on it. If the name servers had the record at once, it is in the
  [wait of 60 seconds](/docs/challenge#the-steps), and the events of the challenge contain `Presented`.
- `false` or empty: it has not started. It waits for another challenge for the same name, or for a free place if many run.

## DNS record for "example.org" not yet propagated

```text
Waiting for DNS-01 challenge propagation: DNS record for "example.org" not yet propagated
```

For the first minutes this is normal. The record was created, and cert-manager waits for the name servers, then
[another 60 seconds](/docs/challenge#the-steps) with the same message.

If it stays for more than ten minutes, ask a name server of the zone for the record:

```console
$ dig +short NS example.org
ns5.kasserver.com.
ns6.kasserver.com.
$ dig +short TXT _acme-challenge.example.org @ns5.kasserver.com
"gfj9Xq...Rg85nM"
```

- The record is there: the cert-manager pod cannot ask these name servers, or it asks a DNS with another view of the
  zone. See [name servers that the cluster cannot reach](/docs/challenge#when-the-cluster-cannot-reach-the-name-servers).
- The record is missing, and the name servers are not those of all-inkl.com: the domain is in the KAS, but its DNS is
  elsewhere. The record has to go [where the DNS is](/docs/zones#a-domain-with-another-dns-provider).

## secrets "allinkl-credentials" is forbidden

```text
failed to load secret "cert-manager/allinkl-credentials": secrets "allinkl-credentials" is forbidden: User "system:serviceaccount:cert-manager:allinkl-webhook" cannot get resource "secrets" in API group "" in the namespace "cert-manager"
```

The webhook may not read the Secret. Add it to the chart value
[`credentials`](/docs/credentials#let-the-webhook-read-it) with the namespace from the message. Kubernetes answers like
this also when the Secret does not exist.

## secrets "allinkl-credentials" not found

The webhook has the right, but there is no such Secret in the namespace before the slash. For a ClusterIssuer that is
the namespace of cert-manager, not the one of the Certificate. See
[which namespace](/docs/credentials#which-namespace).

## no key "username" in secret

```text
no key "username" in secret "cert-manager/allinkl-credentials"
```

The Secret exists, but has other keys than the issuer names. `kubectl describe secret` lists the keys without the
values. Correct the Secret or the `key` in the issuer.

## zone is not hosted in this KAS account

```text
allinkl: ensure dns record: zone "dev.example.org." is not hosted in this KAS account; the resolved zone must be a registered domain of the account, not a subdomain: listing DNS records for "dev.example.org.": kasapi: zone_not_found
```

The zone in quotation marks is the one cert-manager found in the DNS, and the KAS login has no such domain. The zone
tells you why:

| The zone is | Cause |
|---|---|
| your domain | it belongs to [another KAS login](/docs/issuers#several-kas-accounts), or its DNS is [with another provider](/docs/zones#a-domain-with-another-dns-provider) |
| a subdomain | the subdomain is [delegated](/docs/zones#a-subdomain-that-is-a-zone-of-its-own) to other name servers, or the DNS of your cluster has [a zone of its own](/docs/zones#how-the-zone-is-found) for it |
| a top-level domain such as `org.` | the domain in `dnsNames` is misspelled or not registered |

## kas_login_incorrect

```text
allinkl: ensure dns record: listing DNS records for "example.org.": kasapi: authentication failed: kas_login_incorrect
```

Login or password is wrong. The login is the one of the KAS, `w` and digits, not a customer number or an FTP user. A
frequent cause is a line break at the end of the value. This shows it as `$` at the end:

```sh
kubectl -n cert-manager get secret allinkl-credentials \
  -o jsonpath='{.data.username}' | base64 -d | cat -A
```

[Create the Secret](/docs/credentials#create-the-secret) again without it. To try login and password outside the cluster,
use [kascli](https://allinkl.johanneskueber.com/kasapi/docs/authentication/).

## kasapi: flood_protection

```text
allinkl: ensure dns record: listing DNS records for "example.org.": kasapi: flood_protection
```

The KAS API refused the call four times, because calls for this login came too close together. Something else is using
the account: Terraform, external-dns, a script, or a second replica of the webhook. cert-manager tries again by itself.
If it happens often, see [flood protection](/docs/challenge#flood-protection).

## Timeout: request did not complete within requested timeout

```text
Timeout: request did not complete within requested timeout - context deadline exceeded
```

The call took longer than 34 seconds, through a slow KAS API or a long queue. The webhook finishes it anyway, and one
of the next attempts finds the record in place. The log of the webhook has a line with `post-timeout activity` for it.
You have to do something only if it never stops; then check whether the pod reaches `kasapi.kasserver.com` on port 443.

## the server is currently unable to handle the request

```text
the server is currently unable to handle the request (post allinkl.acme.johanneskueber.com)
```

The API server does not reach the webhook. `kubectl describe apiservice v1alpha1.acme.johanneskueber.com` has the
reason at the end. `MissingEndpoints` means that no pod is ready. A timeout there points to a firewall or a
[network policy](/docs/operations#network-policy) between the API server and port 8443 of the pod; on managed clusters
this is often a rule for the nodes.

## cannot create resource "allinkl" in API group

```text
allinkl.acme.example.org is forbidden: User "system:serviceaccount:cert-manager:cert-manager" cannot create resource "allinkl" in API group "acme.example.org" at the cluster scope
```

Compare the group in the message with the chart value `groupName`, which is `acme.johanneskueber.com` if you did not
change it. If they differ, correct `groupName` in the issuer. If they are the same, cert-manager runs under another
ServiceAccount than the chart assumes; set
[`certManager.namespace` and `certManager.serviceAccountName`](/docs/helm-values) to the user in the message.

The same message comes when the webhook is not installed, because its permission went with it. `helm list -A` shows
whether it is there. Challenges that were open at the time [wait for it](/docs/operations#uninstall).

## the server could not find the requested resource

`solverName` in the issuer is wrong. It has to be `allinkl`.

## unknown field

```text
error decoding solver config (allowed fields: usernameKeySecretRef, passwordKeySecretRef): json: unknown field "passwordSecretRef"
```

The issuer has a field in `config` that the webhook does not know, here a misspelled one. Older versions ignored such
fields. Compare it with [the solver config](/docs/issuers#the-solver), correct the issuer and
[start again](#start-again-after-a-fix).

## both name and key must be set

```text
invalid solver config: usernameKeySecretRef: both name and key must be set
```

A reference in `config` is incomplete, or `config` is missing.

## no configured challenge solvers can be used for this challenge

This is an event of the `Order`. The issuer has solvers, but their selectors match none of the names. Add the zone to
`dnsZones` of [one of them](/docs/issuers#several-kas-accounts).

## Error cleaning up challenge

```text
Error cleaning up challenge: error decoding solver config (allowed fields: usernameKeySecretRef, passwordKeySecretRef): json: unknown field "passwordSecretRef"
```

A deleted challenge stays until the webhook has removed its TXT record. cert-manager tries again and again, and starts no
other challenge for the same name meanwhile. This shows which challenges are in deletion and why they stay:

```sh
kubectl get challenges -A -o custom-columns='NAMESPACE:.metadata.namespace,NAME:.metadata.name,DELETED:.metadata.deletionTimestamp,PRESENTED:.status.presented,REASON:.status.reason'
```

Most causes can be repaired, and then the cleanup works at the next attempt: a wrong password, a missing permission, a
Secret that was deleted, a webhook that is down or uninstalled. `flood_protection` and a timeout pass without your help.

Others cannot, because a challenge keeps the solver and the name it was created with. Correcting the issuer or the
Certificate creates a new challenge and does not change the old one. That is so for

- a wrong `config`, `groupName` or `solverName` in the issuer, or a name of a Secret that never existed,
- a zone that is not in the KAS account, also after a misspelled name in `dnsNames`,
- an Issuer whose namespace you deleted while a challenge was open. Its Secret and the Role are gone before the
  cleanup, and the namespace hangs in `Terminating`.

Only if `DELETED` has a date and the reason is one of these, remove the finalizer, the mark that holds the challenge:

```sh
kubectl -n default patch challenge example-org-1-205828434-2651170434 \
  --type merge --patch '{"metadata":{"finalizers":null}}'
```

With it goes the cleanup. In the first two cases there is nothing to clean up, since the webhook never got as far as
writing a record. In the case of the deleted namespace, look into the zone for the TXT record `_acme-challenge` and
delete it in the KAS. `PRESENTED` does not tell: it can be `false` although the record exists.

## Start again after a fix

cert-manager waits longer after each failure, up to 30 minutes. To try at once, delete the order. cert-manager creates
a new one with the corrected issuer:

```sh
kubectl -n default get orders
kubectl -n default delete order example-org-1-205828434
```

If the mistake was in the issuer, the old challenge now [stays in deletion](#error-cleaning-up-challenge) and has to lose
its finalizer before the new one starts.

If the Certificate itself says that issuing failed, cert-manager waits an hour or longer before it orders again.
[`cmctl renew`](https://cert-manager.io/docs/reference/cmctl/#renew) starts a new attempt earlier.

## Report something else

Search the [issues](https://github.com/johnnycube/cert-manager-webhook-all-inkl/issues) or open one, with the reason from
the challenge, the log of the webhook, and the versions of cert-manager and Kubernetes. Leave out the KAS login.
