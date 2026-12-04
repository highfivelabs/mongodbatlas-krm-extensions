// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"testing"

	"github.com/highfivelabs/krm-rest-runtime/kindtest"
)

// Every kind moves from one cluster to another, and back, on the fake API
// without a write (docs/relocation.md in krm-rest-runtime): fenced,
// released, adopted observed, then managed. The fake has no token
// endpoint, as in TestEveryKindOnFake; auth_test.go covers it.
func TestRelocation(t *testing.T) {
	v := *Vendor
	v.AuthorizeE = nil
	kindtest.Relocation(t, Types, &v, Hooks, nil)
}
