#!/usr/bin/env bash
# Requires Bash 4+, jq, oras, GNU tar and md5sum. Uses existing oras login credentials.
set -euo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
release_file="$root/pkg/common/release.json"
checksums_file="$root/pkg/common/checksums.json"
platform=linux-amd64
version=

usage() {
    cat <<'EOF'
Usage: scripts/update_checksums.sh [RELEASE] [OPTIONS]
Fill missing systemd binary MD5 hashes in pkg/common/checksums.json.
Without RELEASE, process the three highest semantic release versions.

Options:
  --platform PLATFORM      linux-amd64 (default) or linux-arm64
  --release-file PATH      Override pkg/common/release.json
  --checksums-file PATH    Override pkg/common/checksums.json
  -h, --help               Show help

Before updating, save the exact original as checksums.json.bak.
Existing backups are preserved using checksums.json.1.bak, .2.bak, etc.
Existing hashes are preserved; mismatches are reported without stopping updates.
Pull or extraction failures leave checksums.json unchanged.
EOF
}

die() { echo "Error: $*" >&2; exit 1; }
while (($#)); do
    case "$1" in
        --platform|--release-file|--checksums-file)
            (($# >= 2)) || die "Missing value for $1"
            case "$1" in
                --platform) platform=$2 ;;
                --release-file) release_file=$2 ;;
                --checksums-file) checksums_file=$2 ;;
            esac
            shift 2 ;;
        -h|--help) usage; exit 0 ;;
        -*) die "Unknown option: $1" ;;
        *) [[ -z "$version" ]] || die "Only one release version may be supplied"
           version=$1; shift ;;
    esac
done
[[ "$platform" == linux-amd64 || "$platform" == linux-arm64 ]] || die "Unsupported platform: $platform"
for tool in jq oras tar md5sum find cmp mktemp; do
    command -v "$tool" >/dev/null || die "Required command not found: $tool"
done

scratch=$(mktemp -d)
staged=
cleanup() {
    rm -rf -- "$scratch"
    [[ -z "$staged" ]] || rm -f -- "$staged"
    return 0
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

if [[ -n "$version" ]]; then
    jq -e --arg v "$version" 'has($v)' "$release_file" >/dev/null || die "Release $version not found"
    selected=$(jq -cn --arg v "$version" '[$v]')
else
    # Compare numeric components and SemVer prerelease identifiers, ignoring build metadata.
    selected=$(jq -c 'keys | sort_by(
        capture("^v?(?<major>[0-9]+)\\.(?<minor>[0-9]+)\\.(?<patch>[0-9]+)(?:-(?<pre>[0-9A-Za-z.-]+))?(?:\\+[0-9A-Za-z.-]+)?$")
        | [(.major|tonumber), (.minor|tonumber), (.patch|tonumber),
           (.pre == null), ((.pre // "") | split(".") | map(
               if test("^[0-9]+$") then [0,tonumber] else [1,.] end))]
    ) | reverse | .[:3]' "$release_file")
fi
[[ $(jq length <<<"$selected") -gt 0 ]] || die "No releases found"
echo "Releases: $(jq -r 'join(", ")' <<<"$selected")"

had_original=false
if [[ -e "$checksums_file" ]]; then
    had_original=true
    cp -- "$checksums_file" "$scratch/original.json"
    cp -- "$scratch/original.json" "$scratch/checksums.json"
else
    echo '{"agents": []}' > "$scratch/checksums.json"
fi
jq -e 'type == "object" and (.agents | type == "array")' "$scratch/checksums.json" >/dev/null || die "Invalid checksums manifest"

# Keep aligned with common.AgentRepos and systemd service binary paths.
# Release tag prefix | organization | artifact | checksum label | binary path
cat > "$scratch/agents" <<'EOF'
kubearmor|kubearmor|kubearmor-systemd|kubearmor|opt/kubearmor/kubearmor
kubearmor_relay|accuknox|kubearmor-relay-server-systemd|kubearmor-relay|opt/kubearmor-relay-server/kubearmor-relay-server
kubearmor_vm_adapter|accuknox|vm-adapter-systemd|kubearmor-vm-adapter|opt/kubearmor-vm-adapter/kubearmor-vm-adapter
spire_agent|accuknox|spire-agent-systemd|spire-agent|opt/spire-agent/spire-agent
sia|accuknox|accuknox-shared-informer-agent-systemd|shared-informer-agent|opt/accuknox-shared-informer-agent/shared-informer-agent
pea|accuknox|accuknox-policy-enforcement-agent-systemd|policy-enforcement-agent|opt/accuknox-policy-enforcement-agent/accuknox-policy-enforcement-agent
feeder_service|accuknox|accuknox-feeder-service-systemd|feeder-service|opt/accuknox-feeder-service/accuknox-feeder-service
discover|accuknox|accuknox-discover-systemd|discover|opt/accuknox-discover/discover
sumengine|accuknox|accuknox-sumengine-systemd|summary-engine|opt/accuknox-sumengine/sumengine
hardening_agent|accuknox|accuknox-hardening-agent-systemd|hardening-agent|opt/accuknox-hardening-agent/hardening
rra|accuknox|accuknox-rra-systemd|rra|usr/local/bin/rra
EOF

declare -A seen=()
changed=0
jobs=0
while IFS= read -r release; do
    while IFS='|' read -r key org name label binary; do
        tag=$(jq -er --arg release "$release" --arg key "${key}_tag" '.[$release][$key] // empty' "$release_file") || continue
        tag=${tag#v}
        reference="docker.io/$org/$name:${tag}_$platform"
        [[ -z "${seen[$reference]:-}" ]] || continue
        seen[$reference]=1
        jobs=$((jobs + 1))
        pull_dir="$scratch/pull-$jobs"
        mkdir -- "$pull_dir"
        echo "Pulling $reference"
        oras pull --output "$pull_dir" "$reference"

        # Extract only the expected binary to stdout; never write archive paths or links.
        matches=0
        while IFS= read -r -d '' archive; do
            tar -tf "$archive" > "$scratch/members" 2>/dev/null || continue
            while IFS= read -r member; do
                normalized=$member
                while [[ "$normalized" == /* || "$normalized" == ./* ]]; do
                    normalized=${normalized#/}
                    normalized=${normalized#./}
                done
                [[ "$normalized" == "$binary" ]] || continue
                details=$(tar -tvf "$archive" -- "$member")
                [[ "$details" == -* ]] || die "Binary is not a regular file: $member"
                matches=$((matches + 1))
                tar -xOf "$archive" -- "$member" > "$scratch/binary"
            done < "$scratch/members"
        done < <(find "$pull_dir" -type f -print0)
        [[ "$matches" -eq 1 ]] || die "Expected one $binary in $reference; found $matches"
        md5=$(md5sum "$scratch/binary")
        md5=${md5%% *}
        echo "MD5 $md5  $binary"

        existing_hashes=$(jq -r --arg org "$org" --arg name "$name" \
            --arg tag "$tag" --arg platform "$platform" --arg md5 "$md5" '
            [.agents[] | select(.registry == "docker.io" and .org == $org and .name == $name)
             | .versions[] | select(.version == $tag and .platform == $platform)
             | .md5 // "" | select(. != "" and . != $md5)] | unique | .[]
            ' "$scratch/checksums.json")
        if [[ -n "$existing_hashes" ]]; then
            while IFS= read -r existing; do
                echo "Warning: MD5 mismatch for $reference: existing=$existing computed=$md5; preserving existing hash" >&2
            done <<< "$existing_hashes"
        fi

        jq --indent 4 --arg org "$org" --arg name "$name" --arg label "$label" \
            --arg tag "$tag" --arg platform "$platform" --arg md5 "$md5" '
            def agent: .registry == "docker.io" and .org == $org and .name == $name;
            def version: .version == $tag and .platform == $platform;
            if any(.agents[]; agent) then . else
                .agents += [{name:$name, label:$label, registry:"docker.io", org:$org, versions:[]}]
            end
            | (.agents[] | select(agent) | .versions) |= (
                if any(.[]; version) then
                    map(if version then
                        if (.md5 // "") == "" then .md5 = $md5
                        else . end
                    else . end)
                else . + [{version:$tag, platform:$platform, md5:$md5}] end
            )' "$scratch/checksums.json" > "$scratch/next.json"
        if ! cmp -s <(jq -Sc . "$scratch/checksums.json") <(jq -Sc . "$scratch/next.json"); then
            changed=$((changed + 1))
        fi
        mv -- "$scratch/next.json" "$scratch/checksums.json"
        rm -rf -- "$pull_dir"
    done < "$scratch/agents"
done < <(jq -r '.[]' <<<"$selected")
((jobs > 0)) || die "Selected releases contain no systemd agent tags"
if ((changed == 0)); then
    echo "All MD5s already present; no changes or backup needed"
    exit 0
fi

mkdir -p -- "$(dirname -- "$checksums_file")"
staged=$(mktemp "$(dirname -- "$checksums_file")/.checksums.XXXXXX")
cp -- "$scratch/checksums.json" "$staged"
if "$had_original"; then
    cmp -s "$checksums_file" "$scratch/original.json" || die "Checksum file changed during processing"
    backup="$checksums_file.bak"
    index=1
    while [[ -e "$backup" ]]; do
        backup="$checksums_file.$index.bak"
        index=$((index + 1))
    done
    (set -o noclobber; cat "$scratch/original.json" > "$backup")
    chmod --reference="$checksums_file" "$staged"
    echo "Backup: $backup"
else
    [[ ! -e "$checksums_file" ]] || die "Checksum file was created during processing"
    chmod 644 "$staged"
fi
mv -- "$staged" "$checksums_file"
staged=
echo "Updated $checksums_file: $changed artifact(s) had missing MD5s added"
