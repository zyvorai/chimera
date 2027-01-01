#!/usr/bin/env bash
# Copyright 2027 Zyvor AI Labs · https://zyvor.dev
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
set -euo pipefail
BASE="${CHIMERA_BASE:-http://127.0.0.1:8989}"
TOKEN="${CHIMERA_ADMIN_TOKEN:?set it to the admin token (chimera prints where it keeps a generated one)}"
NAME="${1:-clean}"
curl -fsS -X POST -H "Authorization: Bearer $TOKEN" "$BASE/__chimera/scenario/$NAME"
echo
