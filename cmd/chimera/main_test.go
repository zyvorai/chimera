// Copyright 2027 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"strings"
	"testing"

	"github.com/zyvorai/chimera/internal/config"
)

func TestDescribeSecretShowsAValueOnlyWhenItMustBeLearned(t *testing.T) {
	const v = "s3cret"
	for name, tc := range map[string]struct {
		origin config.AdminSecret
		shown  bool
	}{
		"configured": {config.AdminSecret{Configured: true}, false},
		"kept":       {config.AdminSecret{File: "/x"}, false},
		"new":        {config.AdminSecret{File: "/x", Created: true}, true},
		"not kept":   {config.AdminSecret{Created: true}, true},
	} {
		if got := describeSecret(v, tc.origin); strings.Contains(got, v) != tc.shown {
			t.Errorf("%s: %q", name, got)
		}
	}
}
