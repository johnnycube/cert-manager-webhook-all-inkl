// SPDX-License-Identifier: MIT
// Derived from cert-manager webhook examples.
// This implements the DNS01 webhook interface: Present / CleanUp at exact FQDN with exact TXT.

// Command webhook-allinkl runs the cert-manager DNS-01 webhook for all-inkl.com.
package main

import (
	"log/slog"
	"os"
	"strings"

	"github.com/cert-manager/cert-manager/pkg/acme/webhook/cmd"
	"github.com/johnnycube/cert-manager-webhook-all-inkl/internal/solver"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))

	group := strings.TrimSpace(os.Getenv("GROUP_NAME"))
	if group == "" {
		group = "acme.johanneskueber.com"
	}
	// Serve the extension API; the port comes from --secure-port (the chart
	// sets 8443) and cert-manager's library handles TLS.
	cmd.RunWebhookServer(group, solver.New())
}
