#!/usr/bin/env bash
set -euo pipefail
# Emit data only. Never source downloaded values as shell code.
current=ci/tools.json
tools=$(jq -c . "$current")
if [[ ${1:-} == update ]]; then
  go=$(curl -fsSL --retry 3 'https://go.dev/dl/?mode=json' | jq -er '[.[] | select(.stable)][0].version')
  vuln=$(curl -fsSL --retry 3 https://proxy.golang.org/golang.org/x/vuln/@latest | jq -er .Version)
  tools=$(gh api repos/goreleaser/goreleaser/releases/latest | jq -ec --arg go "$go" --arg vuln "$vuln" '
    select(.immutable and (.prerelease | not) and (.draft | not)) |
    {go: $go, govulncheck: $vuln, goreleaser: .tag_name,
     sha256: (.assets[] | select(.name == "goreleaser_Linux_x86_64.tar.gz") | .digest | ltrimstr("sha256:"))}')
fi
jq -e --slurpfile old "$current" '
  (.go | test("^go[0-9]+[.][0-9]+[.][0-9]+$")) and
  ([.goreleaser, .govulncheck] | all(test("^v[0-9]+[.][0-9]+[.][0-9]+$"))) and
  (.sha256 | test("^[a-f0-9]{64}$")) and
  (.goreleaser != $old[0].goreleaser or .sha256 == $old[0].sha256)
' <<< "$tools" >/dev/null
for key in go govulncheck goreleaser; do
  { jq -r ".$key" "$current"; jq -r ".$key" <<< "$tools"; } | sort -VC
done
printf '%s\n' "$tools"
