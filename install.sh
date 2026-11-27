#!/usr/bin/env bash
set -Eeuo pipefail
[[ "$EUID" -eq 0 ]] || { echo "Run with sudo."; exit 1; }
ROOT=/opt/lord-dns-core
if [[ ! -d "$ROOT/.git" ]]; then
  apt-get update
  apt-get install -y --no-install-recommends git ca-certificates curl
  rm -rf "$ROOT"
  git clone --depth 1 https://github.com/web-elite/lord-dns-core.git "$ROOT"
fi
cd "$ROOT"
echo "Choose server role:"
echo "1) Iran DNS node"
echo "2) Foreign relay node"
read -r -p "Role [1/2]: " ROLE
case "$ROLE" in
  1) exec bash deploy/iran/install.sh ;;
  2) exec bash deploy/foreign/install.sh ;;
  *) echo "Invalid choice."; exit 1 ;;
esac
