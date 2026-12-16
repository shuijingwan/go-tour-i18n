#!/usr/bin/env bash

# Shared, fail-closed public verification core.  Callers must validate the
# current export before calling these functions and must install EXIT cleanup.

readonly -a SHARED_ASSETS_EXPECTED_BOUNDARY_PATHS=(
    'tour/script.js'
    'tour/static/img/tree.png'
    'tour/static/partials/editor.html'
)
readonly SHARED_ASSETS_CURL_CONNECT_TIMEOUT=5
readonly SHARED_ASSETS_CURL_MAX_TIME=15
readonly SHARED_ASSETS_CURL_RETRY_ATTEMPTS=3
readonly SHARED_ASSETS_PUBLIC_WORKERS=4

SHARED_ASSETS_PUBLIC_BASE_URL=''
SHARED_ASSETS_CURL_NETWORK_OPTIONS=()
SHARED_ASSETS_NETWORK_SSH_HOST=''
SHARED_ASSETS_NETWORK_CONTROL_DIR=''
SHARED_ASSETS_NETWORK_CONTROL_PATH=''
SHARED_ASSETS_NETWORK_PROXY_PORT=''
SHARED_ASSETS_LAST_CURL_EXIT=''
SHARED_ASSETS_LAST_HTTP_STATUS=''
SHARED_ASSETS_LAST_ATTEMPTS=''

shared_assets_public_error() { printf '[verify-shared-assets-production] ERROR: %s\n' "$*" >&2; }

shared_assets_safe_logical_path() {
    local path=$1
    [[ $path =~ ^[A-Za-z0-9._/\&-]+$ && $path != /* && $path != *'..'* && $path != *'//'* && $path != *'\\'* ]]
}

shared_assets_setup_network_ssh() {
    [[ $SHARED_ASSETS_NETWORK_SSH_HOST =~ ^[A-Za-z0-9._-]+$ ]] || {
        shared_assets_public_error "network runner has unsafe SSH alias: $SHARED_ASSETS_NETWORK_SSH_HOST"
        return 1
    }
    # OpenSSH appends a temporary suffix when binding its control socket.
    SHARED_ASSETS_NETWORK_CONTROL_DIR=$(mktemp -d /tmp/go-tour-verify-shared-assets-network.XXXXXX) || return 1
    SHARED_ASSETS_NETWORK_CONTROL_PATH=$SHARED_ASSETS_NETWORK_CONTROL_DIR/control
    SHARED_ASSETS_NETWORK_PROXY_PORT=$(python3 - <<'PY'
import socket
with socket.socket() as listener:
    listener.bind(("127.0.0.1", 0))
    print(listener.getsockname()[1])
PY
    ) || return 1
    ssh -o BatchMode=yes -o ConnectTimeout=10 -o ServerAliveInterval=5 \
        -o ServerAliveCountMax=3 -o ConnectionAttempts=3 -o ControlMaster=yes \
        -o ControlPersist=60 -o "ControlPath=$SHARED_ASSETS_NETWORK_CONTROL_PATH" \
        -N -f -D "127.0.0.1:$SHARED_ASSETS_NETWORK_PROXY_PORT" "$SHARED_ASSETS_NETWORK_SSH_HOST" || {
        shared_assets_public_error "network runner SSH ControlMaster + SOCKS failed: $SHARED_ASSETS_NETWORK_SSH_HOST"
        return 1
    }
    SHARED_ASSETS_CURL_NETWORK_OPTIONS=(--socks5-hostname "127.0.0.1:$SHARED_ASSETS_NETWORK_PROXY_PORT")
    printf '[verify-shared-assets-production] public network runner: %s\n' "$SHARED_ASSETS_NETWORK_SSH_HOST"
}

shared_assets_cleanup_network_ssh() {
    if [[ -n $SHARED_ASSETS_NETWORK_CONTROL_DIR && -n $SHARED_ASSETS_NETWORK_CONTROL_PATH && $SHARED_ASSETS_NETWORK_CONTROL_PATH == "$SHARED_ASSETS_NETWORK_CONTROL_DIR/control" && ${SHARED_ASSETS_NETWORK_CONTROL_DIR##*/} == go-tour-verify-shared-assets-network.* ]]; then
        if [[ -S $SHARED_ASSETS_NETWORK_CONTROL_PATH || -e $SHARED_ASSETS_NETWORK_CONTROL_PATH ]]; then
            ssh -o BatchMode=yes -o ConnectTimeout=10 -o "ControlPath=$SHARED_ASSETS_NETWORK_CONTROL_PATH" \
                -O exit "$SHARED_ASSETS_NETWORK_SSH_HOST" >/dev/null 2>&1 || true
        fi
        rm -f -- "$SHARED_ASSETS_NETWORK_CONTROL_PATH" "$SHARED_ASSETS_NETWORK_CONTROL_PATH.pid"
        rmdir -- "$SHARED_ASSETS_NETWORK_CONTROL_DIR" 2>/dev/null || true
    fi
}

shared_assets_public_curl() {
    curl --connect-timeout "$SHARED_ASSETS_CURL_CONNECT_TIMEOUT" \
        --max-time "$SHARED_ASSETS_CURL_MAX_TIME" \
        "${SHARED_ASSETS_CURL_NETWORK_OPTIONS[@]}" "$@"
}

shared_assets_public_http_request() {
    local url=$1 body=$2 headers=$3 attempt=1 code curl_exit
    while :; do
        # Do not use curl -f: 522/525 must remain observable HTTP statuses.
        if code=$(shared_assets_public_curl -sS -D "$headers" -o "$body" -w '%{http_code}' "$url"); then
            curl_exit=0
        else
            curl_exit=$?
        fi
        if (( curl_exit != 0 )); then
            if [[ $curl_exit == 28 && $attempt -lt $SHARED_ASSETS_CURL_RETRY_ATTEMPTS ]]; then
                printf '[verify-shared-assets-production] transient curl exit 28, retry %d/%d: %s\n' \
                    "$attempt" "$((SHARED_ASSETS_CURL_RETRY_ATTEMPTS - 1))" "$url" >&2
                sleep "$attempt"
                attempt=$((attempt + 1))
                continue
            fi
            SHARED_ASSETS_LAST_CURL_EXIT=$curl_exit
            SHARED_ASSETS_LAST_HTTP_STATUS=${code:-000}
            SHARED_ASSETS_LAST_ATTEMPTS=$attempt
            return 0
        fi
        case $code in
            522|525)
                if (( attempt < SHARED_ASSETS_CURL_RETRY_ATTEMPTS )); then
                    printf '[verify-shared-assets-production] transient HTTP %s, retry %d/%d: %s\n' \
                        "$code" "$attempt" "$((SHARED_ASSETS_CURL_RETRY_ATTEMPTS - 1))" "$url" >&2
                    sleep "$attempt"
                    attempt=$((attempt + 1))
                    continue
                fi
                ;;
        esac
        SHARED_ASSETS_LAST_CURL_EXIT=$curl_exit
        SHARED_ASSETS_LAST_HTTP_STATUS=${code:-000}
        SHARED_ASSETS_LAST_ATTEMPTS=$attempt
        return 0
    done
}

shared_assets_public_request_error() {
    local context=$1 url=$2
    shared_assets_public_error "$context: url=$url curl_exit=$SHARED_ASSETS_LAST_CURL_EXIT http_status=$SHARED_ASSETS_LAST_HTTP_STATUS attempts=$SHARED_ASSETS_LAST_ATTEMPTS"
}

shared_assets_verify_public_entry() {
    local checksum=$1 path=$2 body=$3 headers=$4 got
    local url="$SHARED_ASSETS_PUBLIC_BASE_URL/$path"
    : >"$body" && : >"$headers" || return 1
    shared_assets_public_http_request "$url" "$body" "$headers" || return 1
    if [[ $SHARED_ASSETS_LAST_CURL_EXIT != 0 || $SHARED_ASSETS_LAST_HTTP_STATUS != 200 ]]; then
        shared_assets_public_request_error "public asset request failed: path=$path" "$url"
        return 1
    fi
    case $path in
        *.woff|*.woff2|*.ttf|*.otf|*.eot)
            if ! awk 'tolower($1)=="access-control-allow-origin:" {gsub(/\r/,"",$2);if($2=="*")ok=1} END{exit !ok}' "$headers"; then
                shared_assets_public_error "font CORS policy missing: $path"; return 1
            fi
            ;;
    esac
    if awk 'tolower($1)=="content-type:" && tolower($2) ~ /text\/html/ {bad=1} END{exit !bad}' "$headers"; then
        shared_assets_public_error "static asset served as HTML: $path"; return 1
    fi
    got=$(sha256sum -- "$body") || return 1
    got=${got%% *}
    [[ $got == "$checksum" ]] || { shared_assets_public_error "public asset SHA-256 mismatch: path=$path expected=$checksum actual=$got"; return 1; }
}

shared_assets_verify_public_assets() (
    local manifest=$1 checksum path scratch worker index count pid failed=0
    local -a checksums=() paths=() pids=()
    local -A seen=()
    [[ -f $manifest && ! -L $manifest ]] || return 1
    while IFS=' ' read -r checksum path || [[ -n $checksum || -n $path ]]; do
        [[ $checksum =~ ^[0-9a-f]{64}$ ]] && shared_assets_safe_logical_path "$path" ||
            { shared_assets_public_error 'invalid formal SHA256SUMS entry'; return 1; }
        [[ -z ${seen[$path]+present} ]] ||
            { shared_assets_public_error "duplicate formal SHA256SUMS path: $path"; return 1; }
        seen[$path]=1
        checksums+=("$checksum")
        paths+=("$path")
    done <"$manifest"
    count=${#paths[@]}
    (( count > 0 )) || { shared_assets_public_error 'empty formal SHA256SUMS'; return 1; }
    scratch=$(mktemp -d) || return 1
    # This subshell owns all workers and temporary files. Complete or reap
    # every worker before returning to the caller that owns the SOCKS tunnel.
    trap 'for pid in "${pids[@]}"; do kill "$pid" 2>/dev/null || true; done
          for pid in "${pids[@]}"; do wait "$pid" 2>/dev/null || true; done
          rm -rf -- "$scratch"' EXIT
    trap 'exit 1' HUP INT TERM
    for ((worker=0; worker<SHARED_ASSETS_PUBLIC_WORKERS && worker<count; worker++)); do
        (
            trap 'exit 1' HUP INT TERM
            for ((index=worker; index<count; index+=SHARED_ASSETS_PUBLIC_WORKERS)); do
                shared_assets_verify_public_entry "${checksums[index]}" "${paths[index]}"                     "$scratch/body.$worker" "$scratch/headers.$worker" || exit 1
            done
        ) &
        pids+=("$!")
    done
    for index in "${!pids[@]}"; do
        wait "${pids[index]}" || failed=1
        unset 'pids[index]'
    done
    (( ! failed )) || { shared_assets_public_error 'incomplete exact public inventory'; return 1; }
    printf 'PUBLIC SHA-256 verification: PASS (%d/%d files)\n' "$count" "$count"
)

shared_assets_verify_boundaries() {
    local path headers url
    for path in "${SHARED_ASSETS_EXPECTED_BOUNDARY_PATHS[@]}"; do
        headers=$(mktemp) || return 1
        url="$SHARED_ASSETS_PUBLIC_BASE_URL/$path"
        shared_assets_public_http_request "$url" /dev/null "$headers"
        rm -f -- "$headers"
        if [[ $SHARED_ASSETS_LAST_CURL_EXIT != 0 || $SHARED_ASSETS_LAST_HTTP_STATUS != 404 ]]; then
            shared_assets_public_request_error "expected boundary HTTP 404: path=/$path" "$url"
            return 1
        fi
    done
    printf 'PUBLIC boundary verification: PASS (%d/3 HTTP 404)\n' "${#SHARED_ASSETS_EXPECTED_BOUNDARY_PATHS[@]}"
}
