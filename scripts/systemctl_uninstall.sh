#!/bin/bash
# VERSION: 0.6.3
# AUTHORS: Ogekuri
# @brief Idempotently stop, disable, and remove the systemmonitor systemd user service.
# @satisfies PRJ-011 CTN-015 DES-115 REQ-073
set -euo pipefail

usage() {
    cat <<'EOF'
Usage: systemctl_uninstall.sh [--help]

Stop, disable, and remove the systemmonitor systemd user service while preserving user configuration and Go binaries.
EOF
}

while [[ $# -gt 0 ]]; do
    case "$1" in
        -h|--help)
            usage
            exit 0
            ;;
        *)
            echo "ERROR: Unknown option: $1" >&2
            usage >&2
            exit 1
            ;;
    esac
done

if ! command -v systemctl >/dev/null 2>&1; then
    echo "ERROR: Required tool not found: systemctl" >&2
    exit 1
fi

config_home="${XDG_CONFIG_HOME:-$HOME/.config}"
unit_file="$config_home/systemd/user/systemmonitor.service"

systemctl --user stop systemmonitor.service 2>/dev/null || true
systemctl --user disable systemmonitor.service 2>/dev/null || true

if [[ -e "$unit_file" || -L "$unit_file" ]]; then
    rm -f -- "$unit_file"
    echo "==> [SYSTEMD] Removed unit file: $unit_file"
else
    echo "==> [SYSTEMD] Unit file already absent: $unit_file"
fi

systemctl --user daemon-reload
systemctl --user reset-failed systemmonitor.service 2>/dev/null || true

echo "==> [SYSTEMD] Uninstalled systemmonitor.service (user configuration and binaries preserved)"
