#!/usr/bin/env bash
set -Eeuo pipefail

SUI_DIR="/usr/local/s-ui"
SERVICE="s-ui.service"
SYSTEMD_UNIT="/etc/systemd/system/$SERVICE"
SYSTEMD_DROPIN_DIR="/etc/systemd/system/$SERVICE.d"
CERT_WRITE_DROPIN="$SYSTEMD_DROPIN_DIR/90-s-ui-certificate-paths.conf"
SCRIPT_DIR="$(cd -- "$(dirname -- "$0")" && pwd)"
NEW_BINARY="$SCRIPT_DIR/sui-linux-amd64"
[[ -x "$NEW_BINARY" ]] || NEW_BINARY="$SCRIPT_DIR/sui"
PACKAGE_UNIT="$SCRIPT_DIR/$SERVICE"
BACKUP_DIR="/root/s-ui-backups"
STAMP="$(date +%Y%m%d-%H%M%S)"
BACKUP="$BACKUP_DIR/s-ui-before-traffic-guard-$STAMP.tar.gz"
WAS_ACTIVE=0
CHANGED=0
DROPIN_CREATED=0
MODE=""

fail() {
  echo "ERROR: $*" >&2
  if [[ "$CHANGED" -eq 1 ]]; then rollback 1; fi
  exit 1
}

[[ "$(id -u)" -eq 0 ]] || fail "Run this installer as root."
[[ "$(uname -s)" == Linux ]] || fail "Linux is required."
[[ "$(uname -m)" == x86_64 || "$(uname -m)" == amd64 ]] || fail "This package is for Linux amd64."
[[ -x "$NEW_BINARY" ]] || fail "Missing executable package file: $NEW_BINARY"
[[ -f "$PACKAGE_UNIT" ]] || fail "Missing systemd unit in the release package: $PACKAGE_UNIT"
command -v systemctl >/dev/null || fail "systemctl was not found."

if [[ -e "$CERT_WRITE_DROPIN" || -L "$CERT_WRITE_DROPIN" ]]; then
  printf '[Service]\nReadWritePaths=-/root/.acme.sh -/root/cert\n' | cmp -s - "$CERT_WRITE_DROPIN" || \
    fail "Found a different systemd drop-in at $CERT_WRITE_DROPIN; refusing to replace it."
fi

EXISTING_UNIT=""
for unit_path in "/etc/systemd/system/$SERVICE" "/lib/systemd/system/$SERVICE" "/usr/lib/systemd/system/$SERVICE"; do
  if [[ -e "$unit_path" || -L "$unit_path" ]]; then
    EXISTING_UNIT="$unit_path"
    break
  fi
done

if [[ -x "$SUI_DIR/sui" && -n "$EXISTING_UNIT" ]]; then
  MODE="upgrade"
elif [[ ! -L "$SUI_DIR" && ( ! -e "$SUI_DIR" || ( -d "$SUI_DIR" && -z "$(find "$SUI_DIR" -mindepth 1 -maxdepth 1 -print -quit)" ) ) && -z "$EXISTING_UNIT" ]]; then
  MODE="install"
else
  fail "Found an incomplete or unknown S-UI layout. Refusing to change $SUI_DIR or an existing $SERVICE unit."
fi

version_from_binary() {
  "$1" -v 2>/dev/null | sed -nE 's/^S-UI Panel[[:space:]]+([0-9]+\.[0-9]+\.[0-9]+).*$/\1/p' | head -n 1
}

PACKAGE_VERSION="$(version_from_binary "$NEW_BINARY")"
[[ -n "$PACKAGE_VERSION" ]] || fail "Could not read the S-UI version from the release binary."

if [[ "$MODE" == "upgrade" ]]; then
  CURRENT_VERSION="$(version_from_binary "$SUI_DIR/sui")"
  [[ -n "$CURRENT_VERSION" ]] || fail "Could not read the installed S-UI version; refusing an unverified upgrade."
  LATEST_VERSION="$(printf '%s\n' "$CURRENT_VERSION" "$PACKAGE_VERSION" | sort -V | tail -n 1)"
  [[ "$LATEST_VERSION" == "$PACKAGE_VERSION" ]] || fail "Installed S-UI $CURRENT_VERSION is newer than package $PACKAGE_VERSION."
  echo "Upgrading S-UI $CURRENT_VERSION to $PACKAGE_VERSION."
  if systemctl is-active --quiet "$SERVICE"; then WAS_ACTIVE=1; fi
  mkdir -p "$BACKUP_DIR"
  chmod 700 "$BACKUP_DIR"
else
  echo "Installing S-UI $PACKAGE_VERSION for the first time."
fi

rollback() {
  rc="${1:-$?}"
  trap - ERR
  if [[ "$CHANGED" -eq 1 && "$MODE" == "upgrade" ]]; then
    echo "Installation failed; restoring /usr/local/s-ui from backup..." >&2
    tar -xzf "$BACKUP" -C / || echo "WARNING: automatic restore failed; backup is at $BACKUP" >&2
  elif [[ "$CHANGED" -eq 1 && "$MODE" == "install" ]]; then
    echo "First-time installation failed; disabling the new service and removing its program files..." >&2
    systemctl disable --now "$SERVICE" >/dev/null 2>&1 || true
    rm -f -- "$SYSTEMD_UNIT" "$SUI_DIR/sui.new" "$SUI_DIR/sui" "$SUI_DIR/$SERVICE"
    if [[ "$DROPIN_CREATED" -eq 1 ]]; then rm -f -- "$CERT_WRITE_DROPIN"; fi
    systemctl daemon-reload >/dev/null 2>&1 || true
    rmdir "$SUI_DIR" 2>/dev/null || true
    echo "Any database files created during the failed first start were left in $SUI_DIR/db for diagnosis." >&2
  fi
  if [[ "$CHANGED" -eq 1 && "$MODE" == "upgrade" && "$DROPIN_CREATED" -eq 1 ]]; then
    rm -f -- "$CERT_WRITE_DROPIN"
    rmdir "$SYSTEMD_DROPIN_DIR" 2>/dev/null || true
    systemctl daemon-reload >/dev/null 2>&1 || true
  fi
  if [[ "$WAS_ACTIVE" -eq 1 ]]; then systemctl start "$SERVICE" || true; fi
  exit "$rc"
}
trap rollback ERR

install_cert_write_dropin() {
  if [[ ! -e "$CERT_WRITE_DROPIN" && ! -L "$CERT_WRITE_DROPIN" ]]; then
    install -d -m 0755 "$SYSTEMD_DROPIN_DIR"
    printf '[Service]\nReadWritePaths=-/root/.acme.sh -/root/cert\n' > "$CERT_WRITE_DROPIN"
    chmod 0644 "$CERT_WRITE_DROPIN"
    DROPIN_CREATED=1
  fi
  systemctl daemon-reload
}

if [[ "$MODE" == "upgrade" ]]; then
  if [[ "$WAS_ACTIVE" -eq 1 ]]; then systemctl stop "$SERVICE"; fi
  tar -czf "$BACKUP" -C /usr/local s-ui
  chmod 600 "$BACKUP"
  echo "Backup saved to: $BACKUP"
  CHANGED=1
  install_cert_write_dropin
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
else
  CHANGED=1
  install -d -m 0755 "$SUI_DIR"
  install -m 0755 "$NEW_BINARY" "$SUI_DIR/sui"
  install -m 0644 "$PACKAGE_UNIT" "$SYSTEMD_UNIT"
  install_cert_write_dropin
  systemctl enable "$SERVICE"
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
    echo "ERROR: S-UI did not become healthy after the first start." >&2
    false
  fi

  admin_password="$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')"
  [[ -n "$admin_password" ]] || fail "Could not generate a secure initial admin password."
  admin_result="$("$SUI_DIR/sui" admin -username admin -password "$admin_password")"
  printf '%s\n' "$admin_result"
  grep -q "reset admin credentials success" <<<"$admin_result" || fail "Could not set the initial admin password."
  panel_uri="$("$SUI_DIR/sui" uri 2>/dev/null || true)"
  echo "S-UI is installed, enabled at startup, and healthy."
  echo "Initial panel URL(s):"
  printf '%s\n' "$panel_uri"
  echo "Initial admin username: admin"
  echo "Initial admin password: $admin_password"
  echo "Save this password now. Change it after signing in."
fi

trap - ERR
if [[ "$MODE" == "upgrade" ]]; then
  echo "Traffic guard installed. Database, settings, certificates, and other installation files were retained."
else
  echo "Traffic guard is included. It is disabled by default; enable it in the panel's Traffic management page."
fi
