#!/bin/bash
# VERSION: 0.3.0
# AUTHORS: Ogekuri
# @brief Install, enable, and start the systemmonitor systemd user service.
# @satisfies PRJ-011 CTN-015 DES-115 DES-116 DES-117 DES-118 REQ-072
set -euo pipefail

usage() {
    cat <<'EOF'
Usage: systemctl_install.sh [--binary <path>] [--help]

Install and start the systemmonitor systemd user service (~/.config/systemd/user/systemmonitor.service).
EOF
}

binary_arg=""
while [[ $# -gt 0 ]]; do
    case "$1" in
        --binary)
            if [[ $# -lt 2 || -z "$2" ]]; then
                echo "ERROR: --binary requires a non-empty path" >&2
                exit 1
            fi
            binary_arg="$2"
            shift 2
            ;;
        --binary=*)
            binary_arg="${1#--binary=}"
            if [[ -z "$binary_arg" ]]; then
                echo "ERROR: --binary requires a non-empty path" >&2
                exit 1
            fi
            shift
            ;;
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

resolve_go_bin() {
    local gobin gopath
    gobin=$(go env GOBIN 2>/dev/null || true)
    if [[ -n "$gobin" ]]; then
        printf '%s\n' "$gobin/systemmonitor"
        return 0
    fi
    gopath=$(go env GOPATH 2>/dev/null || true)
    if [[ -n "$gopath" ]]; then
        printf '%s\n' "${gopath%%:*}/bin/systemmonitor"
        return 0
    fi
    return 1
}

script_dir=$(dirname -- "$(readlink -f -- "$0")")
repo_root=$(readlink -f -- "$script_dir/..")

resolved_bin=""
if [[ -n "$binary_arg" ]]; then
    if [[ ! -x "$binary_arg" ]]; then
        echo "ERROR: Specified binary is not executable: $binary_arg" >&2
        exit 1
    fi
    resolved_bin=$(readlink -f -- "$binary_arg")
elif found=$(command -v systemmonitor 2>/dev/null); then
    resolved_bin=$(readlink -f -- "$found")
elif command -v go >/dev/null 2>&1; then
    candidate=$(resolve_go_bin || true)
    if [[ -n "$candidate" && -x "$candidate" ]]; then
        resolved_bin=$(readlink -f -- "$candidate")
    elif [[ -f "$repo_root/go.mod" ]]; then
        echo "==> [INSTALL] Building and installing systemmonitor from $repo_root"
        (
            cd -- "$repo_root"
            go install ./cmd/systemmonitor ./cmd/sysmon
        )
        candidate=$(resolve_go_bin || true)
        if [[ -n "$candidate" && -x "$candidate" ]]; then
            resolved_bin=$(readlink -f -- "$candidate")
        fi
    fi
fi

if [[ -z "$resolved_bin" || ! -x "$resolved_bin" ]]; then
    echo "ERROR: Unable to locate executable systemmonitor binary; install it or pass --binary <path>" >&2
    exit 1
fi

kill_bin=$(type -P kill 2>/dev/null || true)
if [[ -z "$kill_bin" ]]; then
    kill_bin="/bin/kill"
fi

config_home="${XDG_CONFIG_HOME:-$HOME/.config}"
unit_dir="$config_home/systemd/user"
unit_file="$unit_dir/systemmonitor.service"
mkdir -p -- "$unit_dir"

tmp_unit=$(mktemp "$unit_dir/systemmonitor.service.XXXXXX")
cleanup_tmp() {
    rm -f -- "$tmp_unit"
}
trap cleanup_tmp EXIT

cat > "$tmp_unit" <<EOF
[Unit]
Description=Linux System Monitor Service
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=$resolved_bin --serve
ExecReload=$kill_bin -HUP \$MAINPID
KillMode=process
KillSignal=SIGTERM
TimeoutStopSec=20
Restart=on-failure
RestartForceExitStatus=75
RestartSec=3
SyslogIdentifier=systemmonitor
StandardOutput=journal
StandardError=journal
NoNewPrivileges=true

[Install]
WantedBy=default.target
EOF

chmod 0644 -- "$tmp_unit"
mv -f -- "$tmp_unit" "$unit_file"
trap - EXIT

systemctl --user daemon-reload
systemctl --user enable --now systemmonitor.service

echo "==> [SYSTEMD] Installed and started $unit_file (ExecStart=$resolved_bin --serve)"
