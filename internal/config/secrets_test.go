// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNoBuiltInAdminSecrets(t *testing.T) {
	cfg := Default()
	if cfg.AdminToken != "" || cfg.AdminPassword != "" {
		t.Fatalf("built-in admin secrets: %q %q", cfg.AdminToken, cfg.AdminPassword)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestResolveAdminSecretsGeneratesOnceAndKeeps(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	first, second := Default(), Default()
	got, err := ResolveAdminSecrets(&first, dir)
	if err != nil || !got.Token.Created || !got.Password.Created {
		t.Fatalf("first: %+v %v", got, err)
	}
	got, err = ResolveAdminSecrets(&second, dir)
	if err != nil || got.Token.Created || got.Password.Created {
		t.Fatalf("second: %+v %v", got, err)
	}
	if len(first.AdminToken) != 48 || first.AdminToken == first.AdminPassword {
		t.Fatalf("weak values: %q %q", first.AdminToken, first.AdminPassword)
	}
	if first.AdminToken != second.AdminToken || first.AdminPassword != second.AdminPassword {
		t.Fatal("values were not kept")
	}
	st, err := os.Stat(got.Token.File)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("token file: %v %v", st, err)
	}
}

func TestResolveAdminSecretsKeepsConfiguredValues(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	cfg := Default()
	cfg.AdminToken, cfg.AdminPassword = "chimera-admin", "admin"
	got, err := ResolveAdminSecrets(&cfg, dir)
	if err != nil || !got.Token.Configured || !got.Password.Configured {
		t.Fatalf("%+v %v", got, err)
	}
	if cfg.AdminToken != "chimera-admin" || cfg.AdminPassword != "admin" {
		t.Fatal("configured values changed")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("state directory created for configured values: %v", err)
	}
}

func TestResolveAdminSecretsUnwritableStateStaysRandom(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := Default()
	got, err := ResolveAdminSecrets(&cfg, blocker)
	if err == nil || got.Token.File != "" {
		t.Fatalf("%+v %v", got, err)
	}
	if len(cfg.AdminToken) != 48 || len(cfg.AdminPassword) != 48 {
		t.Fatal("secrets left empty")
	}
}
