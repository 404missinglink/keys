#!/usr/bin/env bash
set -euo pipefail
# Test a disposable client build. Never replace the system OpenSSH installation.
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
read -r digest file < ci/openssh.sha256
if [[ ${1:-} == update ]]; then
  latest=$(gh api repos/openssh/openssh-portable/tags --jq '.[].name' |
    sed -nE 's/^V_([0-9]+)_([0-9]+)_P([0-9]+)$/openssh-\1.\2p\3.tar.gz/p' | sort -V | tail -1)
  [[ -n $latest ]]
  if [[ $latest != "$file" ]]; then
    printf '%s\n' "$file" "$latest" | sort -VC
    file=$latest
    digest=''
  fi
fi
curl --retry 3 -fsSL "https://cdn.openbsd.org/pub/OpenBSD/OpenSSH/portable/$file" -o "$work/$file"
if [[ -n $digest ]]; then
  (cd "$work" && printf '%s  %s\n' "$digest" "$file" | sha256sum -c -)
fi
(cd "$work" && sha256sum "$file") > "$work/pin"
(
  cd "$work"
  tar xzf "$file" --strip-components=1
  ./configure --quiet --prefix="$work/client"
  make -s -j2 ssh ssh-keygen ssh-add ssh-agent
)
export PATH="$work:$PATH"
ssh -V
go test -count=1 ./...
if [[ -n ${GITHUB_OUTPUT:-} ]]; then
  printf 'pin=%s\n' "$(<"$work/pin")" >> "$GITHUB_OUTPUT"
fi
