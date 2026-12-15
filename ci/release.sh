#!/usr/bin/env bash
set -euo pipefail
version="0.1.${GITHUB_RUN_NUMBER}"
tag="v$version"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
release=$(jq -er .goreleaser <<< "$TOOLS")
digest=$(jq -er .sha256 <<< "$TOOLS")
curl -fsSL --retry 3 "https://github.com/goreleaser/goreleaser/releases/download/$release/goreleaser_Linux_x86_64.tar.gz" -o "$work/release.tgz"
echo "$digest  $work/release.tgz" | sha256sum -c -
tar xzf "$work/release.tgz" -C "$work" goreleaser
"$work/goreleaser" check
if ! git rev-parse -q --verify "refs/tags/$tag"; then git tag "$tag"; fi
[[ $(git rev-parse "$tag^{commit}") == "$GITHUB_SHA" ]]
"$work/goreleaser" release --clean --skip=publish
(cd dist && sha256sum -c SHA256SUMS)
dpkg-deb -x "dist/keys_${version}_linux_amd64.deb" "$work/deb"
"$work/deb/usr/bin/keys" --help
cmp LICENSE "$work/deb/usr/share/licenses/keys/LICENSE"
tar -xOzf "dist/keys_${version}_linux_amd64.tar.gz" LICENSE | cmp LICENSE -

# Use exactly the tested archives, including their hashes, for brew upgrade.
mkdir -p Formula
{
  printf '%s\n' 'class Keys < Formula' '  desc "Terminal SSH key manager backed by OpenSSH"' \
    '  homepage "https://github.com/404missinglink/keys"' "  version \"$version\"" '  license "MIT"'
  for os in darwin linux; do
    printf '\n  on_%s do\n' "${os/darwin/macos}"
    for arch in arm64 amd64; do
      file="keys_${version}_${os}_${arch}.tar.gz"
      command=on_arm
      if [[ $arch == amd64 ]]; then command=on_intel; fi
      printf '    %s do\n' "$command"
      printf '      url "https://github.com/404missinglink/keys/releases/download/%s/%s"\n' "$tag" "$file"
      printf '      sha256 "%s"\n    end\n' "$(sha256sum "dist/$file" | cut -d' ' -f1)"
    done
    echo '  end'
  done
  printf '\n%s\n' '  def install'
  printf '%s\n' '    bin.install "keys"' '  end' '' '  test do' '    assert_match "keys create", shell_output("#{bin}/keys --help")' '  end' 'end'
} > Formula/keys.rb
ruby -c Formula/keys.rb
