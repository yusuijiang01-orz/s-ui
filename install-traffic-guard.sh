#!/usr/bin/env bash
set -Eeuo pipefail

SUI_DIR="/usr/local/s-ui"
SERVICE="s-ui.service"
SCRIPT_DIR="$(cd -- "$(dirname -- "$0")" && pwd)"
NEW_BINARY="$SCRIPT_DIR/sui-linux-amd64"
[[ -x "$NEW_BINARY" ]] || NEW_BINARY="$SCRIPT_DIR/sui"
BACKUP_DIR="/root/s-ui-backups"
STAMP="$(date +%Y%m%d-%H%M%S)"
BACKUP="$BACKUP_DIR/s-ui-before-traffic-guard-$STAMP.tar.gz"
WAS_ACTIVE=0
CHANGED=0

fail() { echo "ERROR: $*" >&2; exit 1; }

[[ "$(id -u)" -eq 0 ]] || fail "Run this installer as root."
[[ "$(uname -s)" == Linux ]] || fail "Linux is required."
[[ "$(uname -m)" == x86_64 || "$(uname -m)" == amd64 ]] || fail "This package is for Linux amd64."
[[ -x "$NEW_BINARY" ]] || fail "Missing executable package file: $NEW_BINARY"
[[ -x "$SUI_DIR/sui" ]] || fail "No native S-UI installation found at $SUI_DIR; refusing to replace an unknown layout."
[[ -f "/etc/systemd/system/$SERVICE" || -f "/lib/systemd/system/$SERVICE" || -f "/usr/lib/systemd/system/$SERVICE" ]] || fail "Systemd unit $SERVICE was not found."
command -v systemctl >/dev/null || fail "systemctl was not found."

version_from_binary() {
  "$1" -v 2>/dev/null | sed -nE 's/^S-UI Panel[[:space:]]+([0-9]+\.[0-9]+\.[0-9]+).*$/\1/p' | head -n 1
}
CURRENT_VERSION="$(version_from_binary "$SUI_DIR/sui")"
PACKAGE_VERSION="$(version_from_binary "$NEW_BINARY")"
[[ -n "$CURRENT_VERSION" && -n "$PACKAGE_VERSION" ]] || fail "Could not read both S-UI versions; refusing an unverified upgrade."
LATEST_VERSION="$(printf '%s\n' "$CURRENT_VERSION" "$PACKAGE_VERSION" | sort -V | tail -n 1)"
[[ "$LATEST_VERSION" == "$PACKAGE_VERSION" ]] || fail "Installed S-UI $CURRENT_VERSION is newer than package $PACKAGE_VERSION."
echo "Upgrading S-UI $CURRENT_VERSION to $PACKAGE_VERSION."

if systemctl is-active --quiet "$SERVICE"; then WAS_ACTIVE=1; fi
mkdir -p "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR"

rollback() {
  rc=$?
  trap - ERR
  if [[ "$CHANGED" -eq 1 ]]; then
    echo "Installation failed; restoring /usr/local/s-ui from backup..." >&2
    tar -xzf "$BACKUP" -C / || echo "WARNING: automatic restore failed; backup is at $BACKUP" >&2
  fi
  if [[ "$WAS_ACTIVE" -eq 1 ]]; then systemctl start "$SERVICE" || true; fi
  exit "$rc"
}
trap rollback ERR

if [[ "$WAS_ACTIVE" -eq 1 ]]; then systemctl stop "$SERVICE"; fi
tar -czf "$BACKUP" -C /usr/local s-ui
chmod 600 "$BACKUP"
echo "Backup saved to: $BACKUP"
CHANGED=1
install -m 0755 "$NEW_BINARY" "$SUI_DIR/sui.new"
mv -f "$SUI_DIR/sui.new" "$SUI_DIR/sui"
(cd "$SUI_DIR" && ./sui migrate)
if [[ "$WAS_ACTIVE" -eq 1 ]]; then
  systemctl start "$SERVICE"
  healthy=0
  for _ in {1..30}; do
    if systemctl is-active --quiet "$SERVICE" && "$SUI_DIR/sui" healthcheck; then
      healthy=1
      break
    fi
    sleep 1
  done
  if [[ "$healthy" -ne 1 ]]; then
    echo "ERROR: S-UI did not become healthy after the upgrade." >&2
    false
  fi
  echo "S-UI service is active and the panel is listening."
fi
trap - ERR
echo "Traffic guard installed. Database, settings, certificates, and other installation files were retained."
