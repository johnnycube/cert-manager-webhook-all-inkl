---
title: KAS credentials in a Kubernetes Secret
linkTitle: Credentials
weight: 30
description: Store the all-inkl.com KAS login in a Kubernetes Secret, let the cert-manager webhook read exactly that Secret through RBAC, and change the password later.
---

cert-manager-webhook-all-inkl logs in to the KAS API with a KAS login such as `w0123456` and its password. Both stand in
a Kubernetes Secret. The webhook has no right to read any Secret until you name it in the chart value `credentials`.

## Which namespace

| The issuer is a | The Secret belongs in |
|---|---|
| `ClusterIssuer` | the namespace of cert-manager, `cert-manager` in most clusters |
| `Issuer` | the namespace of the Issuer |

For a ClusterIssuer, cert-manager calls this the cluster resource namespace. Its flag `--cluster-resource-namespace`
can name another one. An issuer cannot point to a Secret elsewhere: its config has no field for a namespace.

## Create the Secret

Type the password into a variable instead of the command, so that it stays out of the shell history and the process
list. This works in bash and zsh; `read` shows nothing while you type:

```sh
IFS= read -rs KAS_PASSWORD
printf %s "$KAS_PASSWORD" | kubectl create secret generic allinkl-credentials \
  --namespace cert-manager \
  --from-literal=username=w0123456 \
  --from-file=password=/dev/stdin
unset KAS_PASSWORD
```

The names of the Secret and of its two keys are up to you; the [issuer](/docs/issuers) names them. The webhook takes the
values as they are. A line break at the end, which `echo` adds and `printf %s` does not, becomes part of the password,
and the login fails with `kas_login_incorrect`.

In a Git repository, keep the Secret encrypted or have it created by a tool such as External Secrets or Sealed Secrets.
The webhook does not care where it comes from.

## Let the webhook read it

List the Secret in the values of the chart, under the namespace it is in:

```yaml
credentials:
  - namespace: cert-manager
    secretNames:
      - allinkl-credentials
  - namespace: team-a
    secretNames:
      - allinkl-credentials
```

For each namespace the chart creates one Role and one RoleBinding. The Role allows `get` on the Secrets you named and
nothing else, so the webhook cannot list Secrets or read others. The namespace has to exist before you install the
chart; the Secret may follow later.

`kubectl auth can-i` shows whether it worked:

```console
$ kubectl auth can-i get secret/allinkl-credentials \
> --namespace cert-manager \
> --as system:serviceaccount:cert-manager:allinkl-webhook
yes
```

## Write the Role yourself

If the people who run the chart may not create roles in other namespaces, leave `credentials` empty and apply this in
the namespace of the Secret:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: allinkl-webhook-credentials
  namespace: team-a
rules:
  - apiGroups: [""]
    resources: ["secrets"]
    resourceNames: ["allinkl-credentials"]
    verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: allinkl-webhook-credentials
  namespace: team-a
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: allinkl-webhook-credentials
subjects:
  - kind: ServiceAccount
    name: allinkl-webhook
    namespace: cert-manager
```

The subject is the ServiceAccount of the webhook, named like the release, in the namespace of the release.

## Change the password

Change it in the KAS, then in the Secret. The webhook reads the Secret again for every challenge and logs in anew when
the password is another one. It needs no restart.

## What the login can do

The webhook uses three actions of the KAS API: it lists the records of a zone, adds a TXT record and deletes it. The
login itself can do far more, and everyone who can read the Secret has it. If your domains are split over KAS
subaccounts, use the login of the subaccount that holds the domain.
[Several accounts](/docs/issuers#several-kas-accounts) can stand side by side in one issuer.

The password travels as it is, inside TLS. The KAS API has a second login type that sends a SHA-1 digest; the webhook
does not use it, because an account can have it disabled.

An account with two-factor authentication does not work. The KAS API wants a one-time PIN with each login, and the
webhook has no way to supply one. This follows from the code; it was not tried with a real account.
