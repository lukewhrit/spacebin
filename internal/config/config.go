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
	"fmt"

	env "github.com/caarlos0/env/v9"
	"github.com/lukewhrit/spacebin/internal/util"
)

type Cfg struct {
	// General
	Host           string   `env:"HOST" envDefault:"0.0.0.0" json:"host"`
	Port           int      `env:"PORT" envDefault:"9000" json:"port"`
	Ratelimiter    string   `env:"RATELIMITER" envDefault:"200x5" json:"ratelimiter"`    // Requests x Seconds, per client IP
	TrustedProxies []string `env:"TRUSTED_PROXIES" envDefault:"" json:"trusted_proxies"` // CIDRs of reverse proxies allowed to set X-Forwarded-For
	ConnectionURI  string   `env:"CONNECTION_URI" json:"-"`

	// Web
	Headless              bool   `env:"HEADLESS" envDefault:"false" json:"headless"`                                                                                                                                       // Enable website
	Analytics             string `env:"ANALYTICS" envDefault:"" json:"analytics"`                                                                                                                                          // <script> tag for analytics (leave blank to disable)
	Username              string `env:"USERNAME" envDefault:"" json:"username"`                                                                                                                                            // Basic Auth username. Required to enable Basic Auth
	Password              string `env:"PASSWORD" envDefault:"" json:"password"`                                                                                                                                            // Basic Auth password. Required to enable Basic Auth
	ContentSecurityPolicy string `env:"CSP" envDefault:"default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline';" json:"csp"` // Content Security Policy. Must be changed if you are using analytics.

	// Accounts
	AccountsEnabled bool `env:"ACCOUNTS_ENABLED" envDefault:"false" json:"accounts_enabled"` // Enable accounts

	// Sessions
	SessionTTLHours       int64  `env:"SESSION_TTL_HOURS" envDefault:"720" json:"session_ttl_hours"`
	SessionCookieSecure   bool   `env:"SESSION_COOKIE_SECURE" envDefault:"false" json:"session_cookie_secure"`
	SessionCookieSameSite string `env:"SESSION_COOKIE_SAMESITE" envDefault:"lax" json:"session_cookie_samesite"`
	SessionCookieDomain   string `env:"SESSION_COOKIE_DOMAIN" envDefault:"" json:"session_cookie_domain"`

	// Document
	IDLength      int      `env:"ID_LENGTH" envDefault:"8" json:"id_length"`
	IDType        string   `env:"ID_TYPE" envDefault:"key" json:"id_type"`
	MaxSize       int      `env:"MAX_SIZE" envDefault:"400000" json:"max_size"`        // in bytes
	ExpirationAge int64    `env:"EXPIRATION_AGE" envDefault:"0" json:"expiration_age"` // in hours, 0 never expires
	Documents     []string `env:"DOCUMENTS" envDefault:"" json:"documents"`

	// Collection
	MaxCollectionSize int `env:"MAX_COLLECTION_SIZE" envDefault:"25" json:"max_collection_size"` // Most documents a collection can hold
}

// Config is the loaded config object
var Config Cfg

// Load configuration from the environment, and validate it
func Load() error {
	if err := env.ParseWithOptions(&Config, env.Options{
		Prefix:          "SPACEBIN_",
		RequiredIfNoDef: true,
	}); err != nil {
		return err
	}

	return Config.Validate()
}

// Validate rejects values that parse as their type but that Spacebin can't run with
func (c Cfg) Validate() error {
	reqs, per, err := util.ParseRatelimiterString(c.Ratelimiter)
	if err != nil {
		return fmt.Errorf("invalid ratelimiter %q: %w", c.Ratelimiter, err)
	}

	// A limit of zero requests, or a zero-length window, would reject every request
	if reqs <= 0 || per <= 0 {
		return fmt.Errorf("invalid ratelimiter %q: requests and seconds must both be positive", c.Ratelimiter)
	}

	return nil
}
