---
title: A DNS-01 challenge step by step
linkTitle: A challenge step by step
weight: 60
description: The way of a DNS-01 challenge through cert-manager, the all-inkl.com webhook and the KAS API, with the waits for flood protection and DNS propagation.
---

A certificate through cert-manager-webhook-all-inkl takes one to three minutes, and almost all of that is waiting. One
name took 75 seconds in a test against a fake of the KAS API; `example.org` together with `*.example.org` took two and a
half minutes.

## The steps

1. cert-manager orders the certificate and gets a value for each name. It creates a `Challenge` for each.
2. It [finds the zone](/docs/zones) and sends the challenge to the webhook, through the Kubernetes API server.
3. The webhook reads the KAS login from the Secret, lists the records of the zone, and adds the TXT record
   `_acme-challenge` if no record with this name and value is there. The challenge is now `Presented`.
4. cert-manager asks the authoritative name servers of the zone for the record, every ten seconds, until all of them
   have it.
5. It waits another 60 seconds. This pause is fixed in cert-manager.
6. It tells the ACME server to look. Let's Encrypt reads the record and confirms the name.
7. The webhook lists the zone again and deletes the record whose name and value belong to this challenge.

If the record is missing at the first look in step 4, the challenge shows `DNS record for "example.org" not yet propagated`.
The text then stays until the 60 seconds of step 5 are over. If the record is there at the first look, the challenge
shows no reason at all during step 5.

A renewal goes the same way. cert-manager starts it when a third of the lifetime is left.

## A domain and its wildcard

`example.org` and `*.example.org` both need a record named `_acme-challenge`, with different values. cert-manager
handles challenges for the same name one after the other, so this certificate waits twice. Different names, such as
`www.example.org` and `shop.example.org`, run at the same time, five at once by default. A certificate with ten names
took three minutes in the test.

The webhook deletes by name and value. It does not touch an `_acme-challenge` record that another challenge, or you,
put there.

## Flood protection

The KAS API names a pause after every call and refuses calls that come earlier. The webhook keeps to it: it sends one
request at a time for each KAS login, waits as long as the last answer said, and two seconds where it said nothing. A
refused call is repeated up to three times, after two, four and six more seconds.

A new record costs a login, a listing and the creation, which makes four seconds or more. The session is kept for the
next challenge, so only the first one logs in. Each further name adds two calls to the queue when its record is created
and two more when it is removed.

Other programs on the same KAS login have a queue of their own. If Terraform or external-dns works on the account at
the same moment, a call can be refused. The repetitions cover that in most cases, and cert-manager tries again if they
do not. [Flood protection](https://allinkl.johanneskueber.com/kasapi/docs/flood-protection/) in the kasapi docs has the
details.

## When a step fails

cert-manager repeats a failed call, first after 5 seconds, then after 10, 20 and so on up to 30 minutes. After you have
fixed the cause it can take that long until the next attempt.
[Start again at once](/docs/troubleshooting#start-again-after-a-fix) shows how to skip the wait.

Repetition does no harm. The webhook creates no second record when the first attempt got through, and a record that is
already gone counts as deleted. It keeps no state between the calls, so it may restart at any time.

A call from cert-manager ends after 34 seconds, a limit of the Kubernetes API machinery. A long queue can take longer.
cert-manager then reports a [timeout](/docs/troubleshooting#timeout-request-did-not-complete-within-requested-timeout)
and tries again, while the webhook finishes the first call, and a later attempt finds the record in place. The webhook
itself stops after two minutes.

## When the cluster cannot reach the name servers

Step 4 needs DNS queries, port 53 over UDP and TCP, from the cert-manager pod to the name servers of all-inkl.com. Where
a firewall blocks that, the challenge stays at `not yet propagated`. Let cert-manager ask resolvers that it can reach,
with these values of the cert-manager chart:

```yaml
dns01RecursiveNameservers: "9.9.9.9:53,1.1.1.1:53"
dns01RecursiveNameserversOnly: true
```

A resolver caches the answer that there is no such record, so the check can take longer this way.
