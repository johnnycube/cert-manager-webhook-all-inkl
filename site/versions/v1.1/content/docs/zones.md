---
title: Zones, subdomains and other DNS providers
linkTitle: Zones and subdomains
weight: 50
description: How cert-manager finds the all-inkl.com zone of a name, what works for subdomains and wildcards, and how a CNAME covers a domain whose DNS is hosted elsewhere.
---

cert-manager-webhook-all-inkl writes into the zone that cert-manager tells it. cert-manager asks the DNS for that zone,
and it has to be a domain of the KAS account. Nothing about zones is configured in the webhook.

## How the zone is found

For the name `app.dev.example.org`, cert-manager looks for an SOA record at `_acme-challenge.app.dev.example.org`, then
one label further up, and so on. The first name that has one is the zone. In most cases that is the registered domain,
`example.org`. The webhook then creates the record `_acme-challenge.app.dev` in it.

| Name in the certificate | Record in the zone `example.org` |
|---|---|
| `example.org` | `_acme-challenge` |
| `*.example.org` | `_acme-challenge` |
| `www.example.org` | `_acme-challenge.www` |
| `*.dev.example.org` | `_acme-challenge.dev` |

`*.example.org` covers `www.example.org`, but not `example.org` itself and not `app.dev.example.org`. Put each of them
into `dnsNames` if you need it.

A subdomain does not have to exist in the KAS. Neither an A record nor a subdomain entry is needed for the challenge.

To see the zone before you order a certificate, ask for the SOA record. The owner of the record in the answer is the
zone:

```console
$ dig +noall +answer +authority app.dev.example.org SOA
example.org.    60    IN    SOA    ns5.kasserver.com. …
```

cert-manager uses the name servers in the `/etc/resolv.conf` of its pod, which is the DNS of the cluster. If that DNS
has a zone of its own for your domain, as with split-horizon DNS, cert-manager finds the internal one. Give it public
resolvers then, with this value of the cert-manager chart:

```yaml
dns01RecursiveNameservers: "9.9.9.9:53,1.1.1.1:53"
```

## A subdomain that is a zone of its own

When `dev.example.org` is delegated to other name servers, it has its own SOA record. cert-manager then names
`dev.example.org` as the zone, and KAS does not have it:

```text
allinkl: ensure dns record: zone "dev.example.org." is not hosted in this KAS account; the resolved zone must be a registered domain of the account, not a subdomain: listing DNS records for "dev.example.org.": kasapi: zone_not_found
```

The challenge record has to be where the name servers are that answer for the name. Use the solver of that provider, or
the CNAME from the next section.

## A domain with another DNS provider

A CNAME can send the challenge of any domain to a zone at all-inkl.com. The domain itself stays with its provider, which
then needs no API. Say `example.com` is hosted elsewhere and `example.org` in your KAS account. Create this record once,
at the provider of `example.com`:

```text
_acme-challenge.example.com.  CNAME  _acme-challenge.example-com.example.org.
```

Then tell the solver to follow it:

```yaml
solvers:
  - selector:
      dnsZones:
        - example.com
    dns01:
      cnameStrategy: Follow
      webhook:
        groupName: acme.johanneskueber.com
        solverName: allinkl
        config:
          usernameKeySecretRef: { name: allinkl-credentials, key: username }
          passwordKeySecretRef: { name: allinkl-credentials, key: password }
```

cert-manager resolves the CNAME and asks the webhook for `_acme-challenge.example-com` in `example.org`. The CNAME stays
where it is; renewals use it again. `*.example.com` needs the same single record. Any other name, such as
`www.example.com`, needs a CNAME of its own.

Without `cnameStrategy: Follow`, the webhook would try to write into `example.com`, which fails with `zone_not_found`.

## A domain of another KAS account

`zone_not_found` also means that the domain exists but belongs to another login. Use the login that holds it. Several
logins fit into [one issuer](/docs/issuers#several-kas-accounts).
