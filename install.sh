#!/usr/bin/env bash
set -Eeuo pipefail
[[ "$EUID" -eq 0 ]] || { echo "Run with sudo."; exit 1; }
[[ -r /dev/tty ]] || { echo "Interactive terminal required; run this command from an SSH terminal."; exit 1; }
ROOT=/opt/lord-dns-core
if [[ ! -d "$ROOT/.git" ]]; then
  apt-get update
  apt-get install -y --no-install-recommends git ca-certificates curl
  rm -rf "$ROOT"
  git clone --depth 1 https://github.com/web-elite/lord-dns-core.git "$ROOT"
else
  git -C "$ROOT" fetch --depth 1 origin main
  git -C "$ROOT" reset --hard FETCH_HEAD
fi
cd "$ROOT"
echo "Choose server role:"
echo "1) Iran DNS node"
echo "2) Foreign relay node"
read -r -p "Role [1/2]: " ROLE </dev/tty
case "$ROLE" in
  1) exec bash deploy/iran/install.sh ;;
  2) exec bash deploy/foreign/install.sh ;;
  *) echo "Invalid choice."; exit 1 ;;
esac
