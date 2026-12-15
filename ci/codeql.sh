#!/usr/bin/env bash
set -euo pipefail
# GitHub's managed CodeQL workflow runs independently of the release workflow.
# A successful scan alone does not mean there were no findings.
repo="repos/$GITHUB_REPOSITORY"
for attempt in {1..60}; do
  status=$(gh api "$repo/actions/runs?head_sha=$GITHUB_SHA" | jq -r --arg sha "$GITHUB_SHA" '
    [.workflow_runs[] | select(.path == "dynamic/github-code-scanning/codeql" and
      .head_sha == $sha and .head_branch == "main")] | max_by(.id) | .conclusion // "waiting"')
  case "$status" in
    success)
      scans=$(gh api "$repo/code-scanning/analyses?ref=refs/heads/main&tool_name=CodeQL&per_page=100" |
        jq -c --arg sha "$GITHUB_SHA" '[.[] | select(.commit_sha == $sha and
          .analysis_key == "dynamic/github-code-scanning/codeql:analyze" and
          (.category == "/language:go" or .category == "/language:actions"))]
          | group_by(.category) | map(max_by(.id))')
      if jq -e 'length == 2' <<< "$scans" >/dev/null; then
        jq '.[] | {commit_sha,category,rules_count,results_count,error}' <<< "$scans"
        jq -e 'all(.error == "" and .rules_count > 0 and .results_count == 0)' <<< "$scans"
        exit 0
      fi ;;
    waiting) ;;
    *) echo "CodeQL did not succeed: $status" >&2; exit 1 ;;
  esac
  echo "Waiting for CodeQL on $GITHUB_SHA ($attempt/60)"
  sleep 10
done
echo 'Missing CodeQL results for Go or Actions' >&2
exit 1
