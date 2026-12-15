#!/usr/bin/env bash
set -euo pipefail
# Exercise the real gate with offline API fixtures, including stale results.
export GITHUB_SHA=expected GITHUB_REPOSITORY=example/test
gh() {
  if [[ $2 == */actions/runs* ]]; then
    printf '{"workflow_runs":[{"id":1,"head_sha":"expected","head_branch":"main","path":"dynamic/github-code-scanning/codeql","conclusion":"%s"}]}' "$STATUS"
  else
    printf '%s\n' "$SCANS"
  fi
}
sleep() { exit 1; }
export -f gh sleep
clean=$(jq -nc '["go","actions"] | map({category:("/language:" + .),id:1,
  commit_sha:"expected",analysis_key:"dynamic/github-code-scanning/codeql:analyze",
  rules_count:10,results_count:0,error:""})')
export STATUS=success SCANS="$clean"
bash ci/codeql.sh >/dev/null
for change in '.[0].commit_sha="old"' '.[0].results_count=1' '.[1].error="failed"' '.[0].rules_count=0' 'del(.[1])'; do
  SCANS=$(jq -c "$change" <<< "$clean")
  if bash ci/codeql.sh >/dev/null; then echo "Gate accepted: $change"; exit 1; fi
done
if STATUS=failure SCANS="$clean" bash ci/codeql.sh >/dev/null 2>&1; then exit 1; fi
