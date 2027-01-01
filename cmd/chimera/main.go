// Copyright 2027 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/zyvorai/chimera/internal/config"
	"github.com/zyvorai/chimera/internal/lab"
	"github.com/zyvorai/chimera/internal/selftest"
)

func main() {
	if len(os.Args) < 2 {
		serve(os.Args[1:])
		return
	}
	switch os.Args[1] {
	case "serve":
		serve(os.Args[2:])
	case "selftest":
		runSelftest(os.Args[2:])
	case "print-config":
		printConfig(os.Args[2:])
	case "version":
		fmt.Println("chimera dev")
	default:
		serve(os.Args[1:])
	}
}

func serve(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	configPath := fs.String("config", "", "JSON config file")
	listen := fs.String("listen", "", "override listen address")
	_ = fs.Parse(args)
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	if *listen != "" {
		cfg.Listen = *listen
	}

	var secrets config.AdminSecrets
	if isVSphere(cfg.Persona) { // only this persona has the admin API
		dir, dirErr := config.StateDir()
		secrets, err = config.ResolveAdminSecrets(&cfg, dir)
		if err := errors.Join(dirErr, err); err != nil {
			log.Printf("admin credentials cannot be kept and will change on restart: %v", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	l, err := lab.Start(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Chimera ready\n")
	fmt.Printf("  endpoint: %s\n", l.URL.String())
	fmt.Printf("  username: %s\n", cfg.Username)
	fmt.Printf("  password: %s\n", cfg.Password)
	if isVSphere(cfg.Persona) {
		fmt.Printf("  admin:    %s://%s/__chimera/\n", l.URL.Scheme, l.URL.Host)
		fmt.Printf("  login:    %s / %s\n", cfg.AdminUsername, describeSecret(cfg.AdminPassword, secrets.Password))
		fmt.Printf("  token:    %s\n", describeSecret(cfg.AdminToken, secrets.Token))
	}
	fmt.Printf("  sample VM path: /DC0/vm/DC0_C0_RP0_VM0\n")
	if cfg.AdminPassword == "admin" || cfg.AdminToken == "chimera-admin" {
		fmt.Printf("  \u26a0 A published default admin password or token is configured. Change or remove\n")
		fmt.Printf("    CHIMERA_ADMIN_PASSWORD and CHIMERA_ADMIN_TOKEN; unset values are generated.\n")
	}
	<-ctx.Done()
	cctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = l.Close(cctx)
}

func isVSphere(persona string) bool {
	p := strings.ToLower(strings.TrimSpace(persona))
	return p == "" || p == "vsphere"
}

// describeSecret is what the startup banner shows for an admin credential: a
// generated value once, afterwards where to find it; never a configured one.
func describeSecret(value string, origin config.AdminSecret) string {
	switch {
	case origin.Configured:
		return "(set in configuration)"
	case origin.File == "":
		return value
	case origin.Created:
		return value + " (generated, kept in " + origin.File + ")"
	default:
		return "(generated, see " + origin.File + ")"
	}
}

func runSelftest(args []string) {
	fs := flag.NewFlagSet("selftest", flag.ExitOnError)
	endpoint := fs.String("url", "http://127.0.0.1:8989/sdk", "vCenter URL")
	user := fs.String("user", "administrator@vsphere.local", "username")
	pass := fs.String("pass", "vmware", "password")
	insecure := fs.Bool("insecure", true, "skip TLS verification")
	vm := fs.String("vm", "", "target a specific VM by name instead of the first one found")
	save := fs.String("save", "", "write the full exported disk to this path instead of only reading 4KB")
	_ = fs.Parse(args)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	r, err := selftest.Run(ctx, *endpoint, *user, *pass, *insecure, *vm, *save)
	if err != nil {
		log.Fatal(err)
	}
	b, _ := json.MarshalIndent(r, "", "  ")
	fmt.Println(string(b))
}

func printConfig(args []string) {
	fs := flag.NewFlagSet("print-config", flag.ExitOnError)
	path := fs.String("config", "", "config file")
	_ = fs.Parse(args)
	cfg, err := config.Load(*path)
	if err != nil {
		log.Fatal(err)
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	fmt.Println(string(b))
}
