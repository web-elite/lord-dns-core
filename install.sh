#!/usr/bin/env bash
set -Eeuo pipefail
[[ "$EUID" -eq 0 ]] || { echo "Run with sudo."; exit 1; }
[[ -r /dev/tty ]] || { echo "Interactive terminal required; run from an SSH terminal."; exit 1; }
ROOT=/opt/lord-dns-core
if ! command -v git >/dev/null 2>&1; then
  if ! apt-get update; then echo "WARNING: Some third-party APT indexes failed."; fi
  DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends git ca-certificates curl
fi
if [[ -e "$ROOT" && ! -d "$ROOT/.git" ]]; then echo "$ROOT exists but is not a Git repository. Refusing to overwrite or delete it."; exit 1; fi
if [[ ! -d "$ROOT/.git" ]]; then install -d -m 0755 "$(dirname "$ROOT")"; git clone --depth 1 https://github.com/web-elite/lord-dns-core.git "$ROOT"; else
  if [[ -n "$(git -C "$ROOT" status --porcelain)" ]]; then echo "Local changes detected in $ROOT. Refusing destructive reset."; exit 1; fi
  git -C "$ROOT" fetch --depth 1 origin main
  git -C "$ROOT" reset --hard FETCH_HEAD
fi
cd "$ROOT"
echo "Choose server role:"
echo "1) Iran DNS node (no Unbound/system resolver changes)"
echo "2) Foreign relay node"
read -r -p "Role [1/2]: " ROLE </dev/tty
case "$ROLE" in 1) exec bash deploy/iran/install.sh ;; 2) exec bash deploy/foreign/install.sh ;; *) echo "Invalid choice."; exit 1 ;; esac
