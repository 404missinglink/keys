#!/usr/bin/env bash
set -euo pipefail
[[ $GITHUB_REF == refs/heads/main ]]
[[ $(gh api "repos/$GITHUB_REPOSITORY/commits/main" --jq .sha) == "$GITHUB_SHA" ]]
case "$GITHUB_EVENT_NAME" in
  push)
    tag="v0.1.$GITHUB_RUN_NUMBER"
    if ! gh release view "$tag" >/dev/null 2>&1; then
      gh release create "$tag" --target "$GITHUB_SHA" --title "keys $tag" \
        --notes-file README dist/{*.tar.gz,*.deb,*.rpm,*.pkg.tar.zst,SHA256SUMS}
    fi
    git add Formula/keys.rb
    message="Update Homebrew to $tag" ;;
  schedule|workflow_dispatch)
    [[ $PIN =~ ^[0-9a-f]{64}\ \ openssh-[0-9]+\.[0-9]+p[0-9]+\.tar\.gz$ ]]
    printf '%s\n' "$PIN" > ci/openssh.sha256
    jq . <<< "$TOOLS" > ci/tools.json
    git add ci/openssh.sha256 ci/tools.json
    message='Update tested CI tools and OpenSSH compatibility pins' ;;
  *) exit 1 ;;
esac
if ! git diff --cached --quiet; then
  git -c user.name='github-actions[bot]' -c user.email='41898282+github-actions[bot]@users.noreply.github.com' commit -m "$message"
  git -c 'credential.helper=!gh auth git-credential' push origin HEAD:main
fi
