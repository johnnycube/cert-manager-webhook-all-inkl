// SPDX-License-Identifier: MIT
// Derived from cert-manager webhook examples.
// This implements the DNS01 webhook interface: Present / CleanUp at exact FQDN with exact TXT.

package solver

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	extapi "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
)

// Config is the webhook's solver config: the Secrets holding the KAS login and password.
type Config struct {
	UsernameSecretRef corev1.SecretKeySelector `json:"usernameKeySecretRef"`
	PasswordSecretRef corev1.SecretKeySelector `json:"passwordKeySecretRef"`
}

// validate ensures both credential secret references are fully specified.
// Without this the solver would request a Secret named "" and fail later
// with a confusing error.
func (c *Config) validate() error {
	if c.UsernameSecretRef.Name == "" || c.UsernameSecretRef.Key == "" {
		return errors.New("usernameKeySecretRef: both name and key must be set")
	}
	if c.PasswordSecretRef.Name == "" || c.PasswordSecretRef.Key == "" {
		return errors.New("passwordKeySecretRef: both name and key must be set")
	}
	return nil
}

// loadConfig decodes the solver config strictly and validates it. Unknown
// fields are an error — a misspelled key would otherwise be dropped silently
// and surface later as a missing Secret reference.
func loadConfig(cfgJSON *extapi.JSON) (*Config, error) {
	cfg := Config{}

	if cfgJSON != nil {
		dec := json.NewDecoder(bytes.NewReader(cfgJSON.Raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&cfg); err != nil {
			return &cfg, fmt.Errorf("error decoding solver config (allowed fields: usernameKeySecretRef, passwordKeySecretRef): %w", err)
		}
		if dec.More() {
			return &cfg, errors.New("error decoding solver config: trailing data after the JSON object")
		}
	}

	if err := cfg.validate(); err != nil {
		return &cfg, fmt.Errorf("invalid solver config: %w", err)
	}

	return &cfg, nil
}
