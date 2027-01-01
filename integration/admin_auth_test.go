// Copyright 2027 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/chimera/internal/config"
	"github.com/zyvorai/chimera/internal/lab"
)

func TestDefaultConfigRejectsPublishedAdminCredentials(t *testing.T) {
	cfg := config.Default()
	cfg.Listen = "127.0.0.1:0"
	cfg.VMsPerPool = 1
	cfg.FixtureSizeMB = 1
	l, err := lab.Start(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = l.Close(ctx)
	}()
	base := "http://" + l.URL.Host + "/__chimera"

	status := func(method, path, auth, body string) int {
		req, err := http.NewRequest(method, base+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		return res.StatusCode
	}
	for _, auth := range []string{"", "Bearer ", "Bearer chimera-admin"} {
		if got := status(http.MethodGet, "/state", auth, ""); got != http.StatusUnauthorized {
			t.Errorf("state with %q: %d", auth, got)
		}
	}
	for _, body := range []string{`{"username":"admin","password":"admin"}`, `{"username":"admin","password":""}`} {
		if got := status(http.MethodPost, "/login", "", body); got != http.StatusUnauthorized {
			t.Errorf("login %s: %d", body, got)
		}
	}
}
