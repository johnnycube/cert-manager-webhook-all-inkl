// SPDX-License-Identifier: MIT
// Derived from cert-manager webhook examples.
// This implements the DNS01 webhook interface: Present / CleanUp at exact FQDN with exact TXT.

// The conformance suite needs envtest binaries (TEST_ASSET_ETCD, ...) and real
// KAS credentials in testdata/allinkl, and it writes real DNS records — so it
// is opt-in via: go test -tags conformance. See testdata/allinkl/README.md.

//go:build conformance

package main

import (
	"math/rand"
	"os"
	"testing"

	acmetest "github.com/cert-manager/cert-manager/test/acme"

	"github.com/johnnycube/cert-manager-webhook-all-inkl/internal/solver"
)

var (
	zone = os.Getenv("TEST_ZONE_NAME")
	fqdn string
)

func TestRunsSuite(t *testing.T) {
	// A dotted relative name, as for a real subdomain certificate.
	fqdn = "_acme-challenge." + GetRandomString(20) + "." + zone

	solver := solver.New()
	fixture := acmetest.NewFixture(solver,
		acmetest.SetResolvedZone(zone),
		acmetest.SetResolvedFQDN(fqdn),
		acmetest.SetManifestPath("testdata/allinkl"),
		acmetest.SetAllowAmbientCredentials(false),
	)

	fixture.RunConformance(t)
}

func GetRandomString(n int) string {
	letters := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
