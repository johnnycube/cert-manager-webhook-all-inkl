// SPDX-License-Identifier: MIT

package solver

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/johnnycube/kasapi"
)

// operationTimeout bounds one Present or CleanUp, Secret reads included.
// kasapi waits out KAS flood delays and retries flood_protection faults inside
// a call (up to 2+4+6 s), each KAS HTTP request may take up to 60 s, and calls
// for the same account queue behind each other on the shared client. The
// Kubernetes API server proxies the call and stops waiting after about 60 s,
// so a slow call reaches cert-manager as a timeout while it keeps running here
// — on purpose: Present and CleanUp are idempotent and serialized per login,
// so the retry finds the record already created or already gone. Two minutes
// lets a queued call finish that way; a hung KAS request still ends.
const operationTimeout = 2 * time.Minute

// AllinklClient creates and deletes TXT records through the KAS API. It keeps
// one kasapi.Client per KAS login — kasapi serializes calls and tracks the
// flood delay per Client, and the session is reused across challenges. Present
// and CleanUp for the same login also run one at a time, so two identical
// challenges cannot both find no record and both create one.
type AllinklClient struct {
	mu      sync.Mutex
	clients map[string]cachedClient // by KAS login
}

// cachedClient is a kasapi.Client and the configuration it was built with.
// The password is held in memory only, as the kasapi.Client holds it anyway.
type cachedClient struct {
	pass   string
	apiEP  string
	authEP string
	client *kasapi.Client
	ops    *sync.Mutex // serializes the lookup-then-write of upsert and cleanup
}

// NewAllinklClient returns an AllinklClient with an empty client cache.
func NewAllinklClient() *AllinklClient {
	return &AllinklClient{clients: map[string]cachedClient{}}
}

// Endpoint overrides for tests; empty means the kasapi defaults.
var (
	kasAPIEndpoint  string
	kasAuthEndpoint string
)

// matches reports whether c was built with pass and the current endpoints.
// The password compares in constant time.
func (c cachedClient) matches(pass string) bool {
	return subtle.ConstantTimeCompare([]byte(c.pass), []byte(pass)) == 1 &&
		c.apiEP == kasAPIEndpoint && c.authEP == kasAuthEndpoint
}

// client returns the cached kasapi.Client for user, building it on first use
// and replacing it when the password or the endpoints changed.
func (a *AllinklClient) client(user, pass string) (*kasapi.Client, *sync.Mutex, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	cached, ok := a.clients[user]
	if ok && cached.matches(pass) {
		return cached.client, cached.ops, nil
	}

	client, err := kasapi.New(kasapi.Config{
		Login:    user,
		Password: pass,
		// KAS accounts commonly have sha1 session auth disabled
		// (kas_auth_type_disabled); plain matches the previous behavior.
		AuthType:     kasapi.AuthPlain,
		APIEndpoint:  kasAPIEndpoint,
		AuthEndpoint: kasAuthEndpoint,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("allinkl: %w", err)
	}

	if ok {
		slog.Info("KAS credentials changed, replacing client", "login", user)
	}
	ops := &sync.Mutex{}
	if ok {
		ops = cached.ops // the account is the same; keep its writes serialized
	}
	a.clients[user] = cachedClient{
		pass: pass, apiEP: kasAPIEndpoint, authEP: kasAuthEndpoint,
		client: client, ops: ops,
	}

	return client, ops, nil
}

// wrapZoneErr adds context to a KAS error; a zone_not_found fault gets a hint
// at the usual cause.
func wrapZoneErr(op, zone string, err error) error {
	if errors.Is(err, kasapi.ErrZoneNotFound) {
		return fmt.Errorf("allinkl: %s: zone %q is not hosted in this KAS account; "+
			"the resolved zone must be a registered domain of the account, not a subdomain: %w", op, zone, err)
	}
	return fmt.Errorf("allinkl: %s: %w", op, err)
}

// txtRecord is the challenge record name=key in zone.
func txtRecord(zone, name, key string) kasapi.DNSRecord {
	return kasapi.DNSRecord{Zone: zone, Name: name, Type: "TXT", Data: key}
}

// upsert creates the TXT record name=key in zone unless it already exists, so
// a repeated Present for the same challenge adds no duplicate.
func (a *AllinklClient) upsert(ctx context.Context, user, pass, zone, name, key string) error {
	client, ops, err := a.client(user, pass)
	if err != nil {
		return err
	}
	ops.Lock()
	defer ops.Unlock()

	slog.Info("ensuring DNS TXT record", "zone", zone, "name", name)

	if _, err := client.DNS.Ensure(ctx, txtRecord(zone, name, key)); err != nil {
		return wrapZoneErr("ensure dns record", zone, err)
	}

	return nil
}

// cleanup deletes the TXT records name=key in zone. It matches on name AND
// value so it only deletes the record this challenge created, never a
// concurrent challenge's record (a wildcard and its apex share a name). A
// record that is already gone counts as deleted.
func (a *AllinklClient) cleanup(ctx context.Context, user, pass, zone, name, key string) error {
	client, ops, err := a.client(user, pass)
	if err != nil {
		return err
	}
	ops.Lock()
	defer ops.Unlock()

	records, err := client.DNS.Find(ctx, zone, txtRecord(zone, name, key))
	if err != nil {
		return wrapZoneErr("get dns settings", zone, err)
	}

	for _, r := range records {
		slog.Info("deleting DNS TXT record", "zone", zone, "name", name)
		err := client.DNS.Delete(ctx, r.ID)
		switch {
		case errors.Is(err, kasapi.ErrNotFound):
			slog.Info("DNS TXT record already deleted", "zone", zone, "name", name)
		case err != nil:
			return fmt.Errorf("allinkl: %w", err)
		}
	}

	return nil
}
