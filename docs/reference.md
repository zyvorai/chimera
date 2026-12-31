# Chimera reference

Project layout, the Command Center, personas, Transiva use, fixtures, configuration and admin APIs.

[Back to the README](https://github.com/zyvorai/chimera/blob/main/README.md)

### Project layout

```text
cmd/chimera/             CLI: serve, selftest, print-config
internal/config/         config + environment overrides (incl. persona)
internal/lab/            simulator lifecycle + TLS + HTTP persona start
internal/exportshim/     current vSphere OVF/ExportVm/NFC compatibility
internal/fixture/        generated/real VMDK fixture registry
internal/gateway/        public proxy, APIs, Range, faults and embedded UX
internal/faults/         deterministic scenario state
internal/personas/       nutanix, hyperv, aws, azure + shared store
internal/selftest/       govmomi end-to-end probe
integration/             vSphere + Nutanix/Hyper-V + AWS/Azure compatibility tests
docs/                    UX, architecture, Transiva guide, test matrix
scripts/                 config, scenario, smoke, deploy and packaging helpers
systemd/                 systemd unit (used by packages and deploy-remote.sh)
packaging/               nfpm config for .deb/.rpm builds
.github/workflows/       CI + tagged-release packaging
```

## What is included

### Chimera Command Center UX

Open `http://localhost:8989/__chimera/` after starting the engine.

The embedded, zero-dependency dashboard is a full infrastructure command center:

- premium dark control-plane shell with provider-persona navigation, a foldable sidebar, and full-width stacked panels for readability
- six live KPIs: requests, error rate, active sessions, transferred bytes, exports and response latency
- simulator health ring, uptime and build/version status
- visual datacenter → cluster → host → datastore topology, with a full-screen zoomable view
- traffic-activity donut driven by real gateway request classes
- live request feed with method, path, HTTP status and duration
- searchable/paginated VM inventory with power-state filters, export selection, and a per-VM Fixture badge (real file vs. synthetic)
- VMDK Library: upload a `.vmdk` straight from the browser, or browse and pin a file already staged on the host — with an optional manual VM assignment that overrides the automatic name/round-robin matching. `fixture_vmdk_dir` scanning recurses into subdirectories and supports additional read-only watch directories
- deterministic scenario launcher for clean, slow, flaky and resume paths
- slide-over Fault Studio for latency, status codes, API/NFC failures, stream drops and bandwidth caps
- real username/password login (user `admin`, no default password, changeable from the dashboard's Settings panel) gating every mutating control
- a Settings panel showing the listen address and letting an operator change the admin login live, no restart needed
- responsive desktop/tablet/mobile UI
- no Node/npm runtime and no external CDN dependencies

See [`docs/UX.md`](UX.md).

### vSphere persona — implemented now

- vSphere SOAP/VIM endpoint at `/sdk`
- strict username/password authentication and session cookies
- service content + property collector
- datacenters, clusters, hosts, resource pools, datastores, networks and VMs
- VM discovery through govmomi
- `OvfManager.CreateDescriptor`
- `VirtualMachine.ExportVm`
- `HttpNfcLease` ready/completion/abort/progress behavior
- generated or operator-supplied VMDK fixture
- NFC download URLs
- HTTP `Range` / 206 resume behavior
- deterministic connection drops, 4xx/5xx faults, latency and bandwidth limits
- self-signed HTTPS option (`CHIMERA_TLS=true`)
- admin health/state/scenario APIs, gated by a real login (user `admin`, no default password)

### Nutanix + Hyper-V personas — available

Select with `"persona"` in config or `CHIMERA_PERSONA`. These serve protocol endpoints only (no Command Center yet):

| Persona | Endpoint | Coverage |
|---|---|---|
| Nutanix Prism | `/api/nutanix/v3` | Basic auth, cluster identity, VM list/detail, power-state tasks, deterministic disk export |
| Microsoft Hyper-V | `/wsman` | WS-Man Identify, Enumerate/Pull of `Msvm_ComputerSystem`, `RequestStateChange` |

```bash
CHIMERA_PERSONA=nutanix CHIMERA_USERNAME=admin CHIMERA_PASSWORD=secret go run ./cmd/chimera serve
CHIMERA_PERSONA=hyperv CHIMERA_USERNAME=Administrator CHIMERA_PASSWORD=secret go run ./cmd/chimera serve
```

### AWS + Azure personas — available

Protocol-only cloud surfaces (SigV4 / Bearer). Details: [`docs/AWS_AZURE_PERSONAS.md`](AWS_AZURE_PERSONAS.md).

| Persona | Auth | Coverage |
|---|---|---|
| AWS | SigV4 (`CHIMERA_USERNAME`=access key, `CHIMERA_PASSWORD`=secret) | EC2 Describe/Start/Stop, volumes, CreateSnapshot; EBS List/GetSnapshotBlock |
| Azure | Bearer (`CHIMERA_USERNAME`=subscription ID, `CHIMERA_PASSWORD`=token) | ARM VM list/get/instanceView/start/powerOff; managed disk beginGetAccess + Range SAS |

```bash
CHIMERA_PERSONA=aws CHIMERA_USERNAME=AKIDCHIMERA CHIMERA_PASSWORD=chimera-secret go run ./cmd/chimera serve
CHIMERA_PERSONA=azure CHIMERA_USERNAME=11111111-2222-3333-4444-555555555555 CHIMERA_PASSWORD=chimera-azure-token go run ./cmd/chimera serve
```

## Why this matches Transiva

Transiva's vSphere provider uses govmomi for normal login and inventory. Its export flow creates an OVF descriptor, calls `vm.Export()`, waits for the lease, and downloads each lease item. When a partial local file exists, Transiva sends `Range: bytes=N-`. Chimera implements those exact boundaries so Transiva can exercise its production code path without requiring a physical vCenter.

## Use with Transiva

```bash
./scripts/make-transiva-config.sh > /tmp/transiva-chimera.yaml

cd ../transiva
./scripts/build.sh
./bin/hyperexport --config /tmp/transiva-chimera.yaml
```

Choose `DC0_C0_RP0_VM0` or another VM shown by the Command Center. See [`docs/TRANSIVA.md`](TRANSIVA.md) for detailed retry/resume recipes.

## Export fixture modes

### Generated transport fixture

With `fixture_vmdk` empty, Chimera creates a deterministic byte stream of `fixture_size_mb` and exposes it as `disk-0.vmdk`. This is ideal for testing authentication, inventory, leases, parallel transfers, retries, checkpoints and HTTP Range behavior.

The generated bytes are intentionally **not a valid VMDK**.

### Real VMDK fixture

To exercise downstream conversion paths such as qemu-img/h2kvm, supply a non-sensitive test VMDK:

```bash
CHIMERA_FIXTURE_VMDK=/lab/fixtures/ubuntu-test.vmdk \
./bin/chimera serve -listen 0.0.0.0:8989
```

Chimera never modifies the supplied fixture.

**Under the systemd unit installed by `scripts/deploy-remote.sh`, the fixture path must live outside `/home` and `/root`.** The unit runs with `DynamicUser=yes` and `ProtectHome=yes`, which makes those trees invisible to the service regardless of file permissions — `chimera.service` will start fine but silently fall back to the generated fixture if `CHIMERA_FIXTURE_VMDK`/`_DIR` points under a user's home directory. Stage real fixtures somewhere like `/opt/chimera-fixtures/` instead, set `CHIMERA_FIXTURE_VMDK` in `/etc/chimera/chimera.env` to that path, and `systemctl restart chimera`.

### Directory of VMDKs, one per VM

Point at a directory instead of a single file to give each simulated VM its own disk:

```bash
CHIMERA_FIXTURE_VMDK_DIR=/lab/fixtures \
./bin/chimera serve -listen 0.0.0.0:8989
```

Matching is a three-pass process: any file explicitly pinned to a VM (see "Manual assignment" below) wins first; then a file named after a VM (e.g. `DC0_C0_RP0_VM0.vmdk`, matched on its own basename even when nested in a subdirectory) is assigned to that VM; any leftover files and VMs are then paired off in sorted order. VMs that still get nothing keep the default generated fixture. Mutually exclusive with `fixture_vmdk`. The directory is scanned **recursively** and re-scanned automatically every 5 seconds — drop in (or remove) a file anywhere under it, at any depth, and it's picked up without restarting the server. See the VMDK Library panel in the Command Center, or `GET /__chimera/api/vmdks`, to see the resulting assignment.

Additional read-only directories can be scanned the same way via `fixture_vmdk_dirs` / `CHIMERA_FIXTURE_VMDK_DIRS` (comma-separated) — useful when fixtures live in more than one place on the host. Uploads through the dashboard always land in the primary `fixture_vmdk_dir`; the extra directories only ever contribute files an operator staged there directly.

**Manual assignment** — from the dashboard's VMDK Library card, either upload a `.vmdk` directly from the browser, or browse and pick a file already staged on the host, and optionally assign it to a specific VM. That assignment overrides the automatic name/round-robin matching (reported as `manual` in `GET /__chimera/api/vmdks`) until cleared. The host browser is hard-scoped to the configured fixture directories — it can never reveal an arbitrary path on the host.

Don't have a real VMDK handy? `make fixtures` fetches a small, official, checksummed Alpine Linux cloud image and converts it to VMDK automatically (see `scripts/fetch-sample-fixtures.sh`):

```bash
make fixtures
CHIMERA_FIXTURE_VMDK_DIR=./fixtures ./bin/chimera serve -listen 0.0.0.0:8989
```

`scripts/verify-real-fixture.sh` proves the whole path end-to-end: it exports the assigned VM's disk through the real NFC download (not just `selftest`'s 4KB probe) and confirms `qemu-img info` recognizes the result as a valid disk image.

For the full downstream chain — Chimera → `transiva-export` → h2kvm conversion → libvirt boot — see `../transiva/scripts/e2e-chimera-migrate-remote.sh`. It stages a real fixture (working around the `ProtectHome` restriction above), runs `chimera selftest`, exports the disk, and submits it to `transivad` as a normal migration job so h2kvmctl (not the script) owns conversion, `emit_domain_xml`, `virsh_define` and the post-boot check.

## Configuration

| JSON | Environment | Default |
|---|---|---:|
| `persona` | `CHIMERA_PERSONA` | `vsphere` (`nutanix`, `hyperv`, `aws`, `azure`) |
| `listen` | `CHIMERA_LISTEN` | `0.0.0.0:8989` |
| `public_host` | `CHIMERA_PUBLIC_HOST` | listener address |
| `tls` | `CHIMERA_TLS` | `false` |
| `username` | `CHIMERA_USERNAME` | `administrator@vsphere.local` |
| `password` | `CHIMERA_PASSWORD` | `vmware` |
| `datacenters` | `CHIMERA_DATACENTERS` | `1` |
| `clusters` | `CHIMERA_CLUSTERS` | `1` |
| `hosts_per_dc` | `CHIMERA_HOSTS_PER_DC` | `0` |
| `hosts_per_cluster` | `CHIMERA_HOSTS_PER_CLUSTER` | `1` |
| `datastores` | `CHIMERA_DATASTORES` | `1` |
| `vms_per_pool` | `CHIMERA_VMS_PER_POOL` | `3` |
| `soap_delay_ms` | `CHIMERA_SOAP_DELAY_MS` | `0` |
| `admin_token` | `CHIMERA_ADMIN_TOKEN` | generated once |
| `admin_username` | `CHIMERA_ADMIN_USERNAME` | `admin` |
| `admin_password` | `CHIMERA_ADMIN_PASSWORD` | generated once |
| `fixture_vmdk` | `CHIMERA_FIXTURE_VMDK` | generated fixture |
| `fixture_vmdk_dir` | `CHIMERA_FIXTURE_VMDK_DIR` | generated fixture |
| `fixture_vmdk_dirs` | `CHIMERA_FIXTURE_VMDK_DIRS` (comma-separated) | none |
| `fixture_size_mb` | `CHIMERA_FIXTURE_SIZE_MB` | `16` |

`username`/`password` are the simulated vCenter login used by API clients (govc, Transiva, etc.) — unrelated to `admin_username`/`admin_password`, which gate the Chimera dashboard's own login.

## Admin APIs

Public read endpoints (plus the login exchange below):

```text
GET  /__chimera/health
GET  /__chimera/api/bootstrap
GET  /__chimera/api/inventory
GET  /__chimera/api/vmdks
GET  /__chimera/api/telemetry
POST /__chimera/login
```

`GET /__chimera/api/telemetry` returns gateway-derived live metrics and a bounded recent-request feed. Dashboard polling under `/__chimera` is intentionally excluded from those counters so the UI does not create its own traffic metrics.

`POST /__chimera/login` exchanges an `{"username","password"}` body (user `admin` by default) for the admin bearer token — this is what the dashboard's login form calls; scripts can call it directly too, or just use the token printed at startup.

Every other endpoint is protected and requires:

```text
Authorization: Bearer <admin token>
```

Available protected operations:

```text
GET  /__chimera/state
POST /__chimera/faults
POST /__chimera/reset
POST /__chimera/scenario/clean
POST /__chimera/scenario/slow
POST /__chimera/scenario/flaky
POST /__chimera/scenario/resume
POST /__chimera/admin/credentials       # change the dashboard login: {"username","password"}
POST /__chimera/api/vmdks/upload        # multipart "file" (+optional "vm_name") into fixture_vmdk_dir
GET  /__chimera/api/vmdks/browse        # ?root=<index>&path=<relative> — list files under a configured fixture root
POST /__chimera/api/vmdks/assign        # {"root","file_name","vm_name"} — pin a file already on disk to a VM
```

Example fault policy:

```bash
curl -X POST \
  -H "Authorization: Bearer $CHIMERA_ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  http://localhost:8989/__chimera/faults \
  -d '{
    "latency_ms":250,
    "fail_next":1,
    "fail_status":503,
    "nfc_fail_next":1,
    "nfc_drop_next":1,
    "nfc_drop_after_bytes":2097152,
    "bandwidth_bytes_per_sec":1048576
  }'
```

Built-in scenarios:

```bash
./scripts/scenario.sh clean
./scripts/scenario.sh slow
./scripts/scenario.sh flaky
./scripts/scenario.sh resume
```

The `resume` scenario aborts the next export stream after 2 MiB. A compatible client can retry with `Range: bytes=N-` and continue from the partial offset.

## Testing

```bash
make test
make build
```

Then:

```bash
make run
./bin/chimera selftest \
  -url http://localhost:8989/sdk \
  -user administrator@vsphere.local \
  -pass vmware
```

See [`docs/TEST_MATRIX.md`](TEST_MATRIX.md) for the acceptance matrix.

## Part of the Zyvor stack

| Product | Role next to Chimera |
|---|---|
| **Chimera** | Infrastructure protocol simulator for integration tests |
| **[Transiva](https://github.com/zyvorai/zyvor-transiva)** | VM migration; Chimera implements the exact govmomi export boundaries Transiva's vSphere provider uses ([guide](TRANSIVA.md)) |
| **[h2kvm](https://github.com/zyvorai/zyvor-h2kvm)** | Disk conversion downstream of Transiva in the Chimera → Transiva → h2kvm → libvirt end-to-end chain |
| **[Argus](https://zyvorai.github.io/zyvor-argus-site/)** | Autonomous QA; pairs with Chimera when the app under test talks to an infrastructure API |

→ [zyvor.dev](https://zyvor.dev)
