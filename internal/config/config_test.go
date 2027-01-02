/*
 * Copyright 2020-2026 Luke Whritenour

 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at

 *     http://www.apache.org/licenses/LICENSE-2.0

 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestLoad runs the Load() function, ensures it doesn't error and populates the Config struct
func TestLoad(t *testing.T) {
	t.Setenv("SPACEBIN_CONNECTION_URI", "host=localhost port=5432 user=spacebin database=spacebin sslmode=disable")

	if Load() != nil {
		t.Fail()
	}

	require.EqualValues(t, Config, Cfg{
		Host:                  "0.0.0.0",
		Port:                  9000,
		Ratelimiter:           "200x5",
		IDLength:              8,
		IDType:                "key",
		MaxSize:               400_000,
		Headless:              false,
		ConnectionURI:         "host=localhost port=5432 user=spacebin database=spacebin sslmode=disable",
		ContentSecurityPolicy: "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline';",
		MaxCollectionSize:     25,
		SessionTTLHours:       720,
		SessionCookieSecure:   false,
		SessionCookieSameSite: "lax",
		SessionCookieDomain:   "",
	})
}

// TestLoadRejectsInvalidRatelimiter ensures a malformed or non-positive ratelimiter stops Spacebin from starting
func TestLoadRejectsInvalidRatelimiter(t *testing.T) {
	t.Setenv("SPACEBIN_CONNECTION_URI", "host=localhost port=5432 user=spacebin database=spacebin sslmode=disable")

	for _, rl := range []string{"invalid-format", "200x5x10", "1,000x2.0", "0x5", "200x0", "-1x5"} {
		t.Run(rl, func(t *testing.T) {
			t.Setenv("SPACEBIN_RATELIMITER", rl)
			require.ErrorContains(t, Load(), "invalid ratelimiter")
		})
	}
}

// TestLoadRejectsUnparsableEnv ensures values that don't parse as their type are reported
func TestLoadRejectsUnparsableEnv(t *testing.T) {
	t.Setenv("SPACEBIN_CONNECTION_URI", "host=localhost port=5432 user=spacebin database=spacebin sslmode=disable")
	t.Setenv("SPACEBIN_PORT", "not-a-number")

	require.ErrorContains(t, Load(), `field "Port"`)
}
