// SPDX-License-Identifier: MIT

package solver

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/johnnycube/kasapi"
)

// fakeZone is a KAS zone held in memory: get_dns_settings lists it,
// add_dns_settings and delete_dns_settings change it.
type fakeZone struct {
	mu      sync.Mutex
	records map[string][2]string // id -> name, data
	nextID  int
	adds    int
	// deleteFault, when set, is the fault every delete_dns_settings returns.
	deleteFault string
}

func newFakeZone() *fakeZone { return &fakeZone{records: map[string][2]string{}} }

func (z *fakeZone) handle(action string, params map[string]any) (string, string) {
	z.mu.Lock()
	defer z.mu.Unlock()
	switch action {
	case "get_dns_settings":
		var b strings.Builder
		for id, r := range z.records {
			b.WriteString(dnsRecordXML(id, r[0], "TXT", r[1]))
		}
		return b.String(), ""
	case "add_dns_settings":
		z.nextID++
		z.adds++
		id := strings.Repeat("9", z.nextID)
		z.records[id] = [2]string{params["record_name"].(string), params["record_data"].(string)}
		return id, ""
	case "delete_dns_settings":
		if z.deleteFault != "" {
			return "", z.deleteFault
		}
		delete(z.records, params["record_id"].(string))
		return "TRUE", ""
	}
	return "", "unexpected_action_" + action
}

func TestPresentTwiceCreatesOneRecord(t *testing.T) {
	zone := newFakeZone()
	withFakeKas(t, zone.handle)

	s := newTestSolver(kasSecret(map[string]string{"user": "w0123456", "pass": "secret"}))
	ch := challengeRequest("_acme-challenge.example.com.")
	for i := range 2 {
		if err := s.Present(ch); err != nil {
			t.Fatalf("Present #%d: %v", i+1, err)
		}
	}
	if zone.adds != 1 || len(zone.records) != 1 {
		t.Errorf("adds = %d, records = %v; want one record", zone.adds, zone.records)
	}

	if err := s.CleanUp(ch); err != nil {
		t.Fatalf("CleanUp: %v", err)
	}
	if len(zone.records) != 0 {
		t.Errorf("records after CleanUp = %v, want none", zone.records)
	}
}

func TestConcurrentPresentSharesClient(t *testing.T) {
	zone := newFakeZone()
	srv := withFakeKas(t, zone.handle)

	s := newTestSolver(kasSecret(map[string]string{"user": "w0123456", "pass": "secret"}))
	const n = 8
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := range n {
		wg.Go(func() {
			ch := challengeRequest("_acme-challenge.example.com.")
			ch.Key = "token-" + strings.Repeat("x", i+1)
			errs <- s.Present(ch)
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("Present: %v", err)
		}
	}

	if got := len(s.a.clients); got != 1 {
		t.Errorf("cached clients = %d, want 1", got)
	}
	if got := srv.AuthCalls.Load(); got != 1 {
		t.Errorf("KasAuth calls = %d, want 1 (one shared session)", got)
	}
	if zone.adds != n {
		t.Errorf("adds = %d, want %d", zone.adds, n)
	}
}

func TestCleanUpRecordAlreadyGone(t *testing.T) {
	zone := newFakeZone()
	zone.records["7"] = [2]string{"_acme-challenge", "token-value"}
	zone.deleteFault = "record_id_not_found"
	withFakeKas(t, zone.handle)

	s := newTestSolver(kasSecret(map[string]string{"user": "w0123456", "pass": "secret"}))
	if err := s.CleanUp(challengeRequest("_acme-challenge.example.com.")); err != nil {
		t.Fatalf("CleanUp with the record already deleted: %v", err)
	}

	zone.deleteFault = "record_changeable_no"
	if err := s.CleanUp(challengeRequest("_acme-challenge.example.com.")); err == nil ||
		!strings.Contains(err.Error(), "record_changeable_no") {
		t.Fatalf("CleanUp with a delete fault: err = %v, want record_changeable_no", err)
	}
}

func TestZoneNotFoundHint(t *testing.T) {
	withFakeKas(t, func(string, map[string]any) (string, string) { return "", "zone_not_found" })

	s := newTestSolver(kasSecret(map[string]string{"user": "w0123456", "pass": "secret"}))
	for op, fn := range map[string]func() error{
		"Present": func() error { return s.Present(challengeRequest("_acme-challenge.example.com.")) },
		"CleanUp": func() error { return s.CleanUp(challengeRequest("_acme-challenge.example.com.")) },
	} {
		err := fn()
		if !errors.Is(err, kasapi.ErrZoneNotFound) || !strings.Contains(err.Error(), "registered domain") {
			t.Errorf("%s: err = %v, want zone_not_found with a hint", op, err)
		}
	}
}

func TestCreateZoneNotFoundHint(t *testing.T) {
	withFakeKas(t, func(action string, _ map[string]any) (string, string) {
		if action == "get_dns_settings" {
			return "", "empty_list"
		}
		return "", "zone_not_found"
	})

	err := NewAllinklClient().upsert(t.Context(), "w0123456", "secret", "sub.example.com.", "_acme-challenge", "token-value")
	if err == nil || !strings.Contains(err.Error(), "ensure dns record") || !strings.Contains(err.Error(), "registered domain") {
		t.Fatalf("upsert: err = %v, want ensure dns record with the zone hint", err)
	}
}

func TestClientCacheKey(t *testing.T) {
	if clientKey("w0123456", "secret") == clientKey("w0123456", "other") {
		t.Error("clientKey is the same for different passwords")
	}
	if key := clientKey("w0123456", "secret"); strings.Contains(key, "secret") {
		t.Errorf("clientKey %q contains the plaintext password", key)
	}

	a := NewAllinklClient()
	first, _, err := a.client("w0123456", "secret")
	if err != nil {
		t.Fatal(err)
	}
	again, _, _ := a.client("w0123456", "secret")
	if again != first {
		t.Error("same credentials: got a new client, want the cached one")
	}
	changed, _, err := a.client("w0123456", "rotated")
	if err != nil {
		t.Fatal(err)
	}
	if changed == first {
		t.Error("changed password: got the old client, want a new one")
	}
	if len(a.clients) != 1 || a.clients["w0123456"].client != changed {
		t.Errorf("cache = %v, want one entry holding the new client", a.clients)
	}

	if _, _, err := a.client("w0123457", ""); err == nil {
		t.Error("empty password: want error from kasapi.New")
	}
}

func TestConcurrentIdenticalPresentCreatesOneRecord(t *testing.T) {
	zone := newFakeZone()
	withFakeKas(t, zone.handle)

	s := newTestSolver(kasSecret(map[string]string{"user": "w0123456", "pass": "secret"}))
	const n = 8
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for range n {
		wg.Go(func() { errs <- s.Present(challengeRequest("_acme-challenge.example.com.")) })
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("Present: %v", err)
		}
	}

	if zone.adds != 1 {
		t.Errorf("adds = %d, want 1: the same challenge must not create duplicates", zone.adds)
	}
}
