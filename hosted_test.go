// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"errors"
	"net/http"
	"testing"

	"github.com/highfivelabs/krm-rest-runtime/rest"
)

// Atlas's own calls (the token exchange, the App Services sign-in, the org
// service account's delete) keep to the manager's endpoint policy: under
// "public", only Atlas's hosts, over https.
func TestAtlasCallsKeepToEndpointPolicy(t *testing.T) {
	saved := rest.DefaultPolicy
	defer func() { rest.DefaultPolicy = saved }()
	rest.DefaultPolicy.Endpoints = rest.EndpointsPublic
	for _, u := range []string{"https://elsewhere.example.org/api/oauth/token", "http://cloud.mongodb.com/api/oauth/token", "https://127.0.0.1/api/oauth/token"} {
		req, _ := http.NewRequest(http.MethodPost, u, nil)
		if _, err := atlasDo(req); !errors.Is(err, rest.ErrEndpointPolicy) {
			t.Errorf("%s: %v, want ErrEndpointPolicy", u, err)
		}
	}
	for _, h := range []string{"cloud.mongodb.com", "services.cloud.mongodb.com", "cloud.mongodbgov.com"} {
		if !rest.HostAllowed(Vendor.AllowedHosts, h) {
			t.Errorf("%s is not allowed", h)
		}
	}
}
