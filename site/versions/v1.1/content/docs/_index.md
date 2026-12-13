---
title: cert-manager-webhook-all-inkl documentation
linkTitle: Docs
description: How to install and run the cert-manager DNS-01 webhook for all-inkl.com, configure issuers for one or several KAS accounts, and find out why a challenge fails.
weight: 1
sidebar:
  open: true
---

This is the documentation of cert-manager-webhook-all-inkl {{< version >}}, a DNS-01 solver that gets certificates from
Let's Encrypt for domains at all-inkl.com. Start with [the first certificate](/docs/getting-started).

| You want to | Read |
|---|---|
| get a wildcard certificate, from zero | [Getting started](/docs/getting-started) |
| install from a Git repository | [Flux and Argo CD](/docs/flux-argo-cd) |
| store the KAS login and let the webhook read it | [Credentials](/docs/credentials) |
| write an issuer, or use several KAS accounts | [Issuers](/docs/issuers) |
| know whether a subdomain works, or use a domain with another DNS provider | [Zones and subdomains](/docs/zones) |
| know why it takes minutes | [A challenge step by step](/docs/challenge) |
| look up a chart value | [Helm values](/docs/helm-values) |
| read logs, scale, write a network policy, uninstall | [Operation](/docs/operations) |
| verify signatures, review the permissions | [Security](/docs/security) |
| move to a new version or from the chart `allinkl-webhook` | [Upgrade](/docs/upgrade) |
| understand an error message | [Troubleshooting](/docs/troubleshooting) |

KAS stands for Kunden-Administrations-System, the customer panel of all-inkl.com. The webhook uses the API behind it
through the Go package [kasapi](https://allinkl.johanneskueber.com/kasapi/). Both are unofficial.
