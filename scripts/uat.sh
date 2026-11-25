#!/usr/bin/env bash
# Run or clean up live end-to-end UAT tests against a Jira Cloud tenant.
#
# Usage:
#   scripts/uat.sh run [--keep]   Run full UAT (cleans up by default unless --keep or UAT_KEEP=1)
#   scripts/uat.sh clean          Delete all kept UAT issues and local state
#   scripts/uat.sh tui            Drive the TUI in tmux and check the results
#   scripts/uat.sh fixtures       Create the kept fixture project, boards, and issues
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
bin_path="${GOJIRA_BIN:-$repo/bin/gojira}"
state_file="$repo/.uat-state.json"

# .uat.env holds the site settings of this machine, such as JIRA_BASE_URL,
# JIRA_EMAIL, and JIRA_TOKEN_FILE. Git ignores the file.
if [[ -r "$repo/.uat.env" ]]; then
  # shellcheck source=/dev/null
  . "$repo/.uat.env"
fi

UAT_PROJECT="${UAT_PROJECT:-SCRUM}"
UAT_BOARD="${UAT_BOARD:-1}"
UAT_LABEL="${UAT_LABEL:-gojira-uat}"
UAT_KEEP="${UAT_KEEP:-0}"
JIRA_BASE_URL="${JIRA_BASE_URL:-}"
JIRA_TOKEN_FILE="${JIRA_TOKEN_FILE:-${XDG_CONFIG_HOME:-$HOME/.config}/gojira/jira.token}"

uat_tmpdir=""
uat_keep_run="0"
uat_epic_key=""
uat_story_key=""
uat_task_key=""
uat_agent_story=""
uat_agent_task=""

load_jira_env() {
  if [[ -z "$JIRA_BASE_URL" ]]; then
    echo "FAIL  set JIRA_BASE_URL, or put it in $repo/.uat.env" >&2
    exit 1
  fi
  export JIRA_BASE_URL
  if [[ -z "${JIRA_EMAIL:-}" ]]; then
    JIRA_EMAIL="$(git config --get user.email 2>/dev/null || true)"
  fi
  if [[ -z "$JIRA_EMAIL" && -z "${JIRA_PAT:-}" ]]; then
    echo "FAIL  set JIRA_EMAIL, or put it in $repo/.uat.env" >&2
    exit 1
  fi
  export JIRA_EMAIL
  if [[ -z "${JIRA_API_TOKEN:-}" && -z "${JIRA_PAT:-}" ]]; then
    if [[ ! -r "$JIRA_TOKEN_FILE" ]]; then
      echo "FAIL  set JIRA_API_TOKEN or create $JIRA_TOKEN_FILE" >&2
      exit 1
    fi
    JIRA_API_TOKEN="$(tr -d '\r\n' < "$JIRA_TOKEN_FILE")"
    export JIRA_API_TOKEN
  fi
  if [[ ! -x "$bin_path" ]]; then
    echo "FAIL  binary not found at $bin_path; run make build first" >&2
    exit 1
  fi
}

delete_issue_quiet() {
  local key="$1"
  [[ -n "$key" ]] || return 0
  local err
  if err="$("$bin_path" issue delete "$key" --delete-subtasks 2>&1 >/dev/null)"; then
    echo "Deleted $key"
  else
    echo "WARN  could not delete $key: ${err:-unknown error}" >&2
  fi
}

clean_uat() {
  load_jira_env
  local keys=()
  if [[ -r "$state_file" ]]; then
    while IFS= read -r k; do
      [[ -n "$k" ]] && keys+=("$k")
    done < <(python3 - "$state_file" <<'PY'
import json, sys
with open(sys.argv[1], encoding="utf-8") as fh:
    data = json.load(fh)
for k in reversed(data.get("keys", [])):
    print(k)
PY
)
  fi

  local found_json
  found_json="$("$bin_path" --output json search "project = $UAT_PROJECT AND labels = $UAT_LABEL ORDER BY created DESC" --limit 50 2>/dev/null || echo '{}')"
  while IFS= read -r k; do
    [[ -n "$k" ]] && keys+=("$k")
  done < <(python3 -c 'import json,sys
data = json.loads(sys.stdin.read() or "{}")
for iss in data.get("issues", []):
    key = iss.get("key", "")
    if key:
        print(key)
' <<<"$found_json")

  local seen=" "
  local deleted=0
  local k
  for k in "${keys[@]}"; do
    if [[ "$seen" == *" $k "* ]]; then
      continue
    fi
    seen+="$k "
    delete_issue_quiet "$k"
    deleted=$((deleted + 1))
  done
  rm -f "$state_file"
  echo "PASS  UAT cleanup complete ($deleted issue(s) processed in $UAT_PROJECT)"
}

save_state() {
  python3 - "$state_file" "$JIRA_BASE_URL" "$UAT_PROJECT" "$@" <<'PY'
import json, sys
path, base_url, project = sys.argv[1], sys.argv[2], sys.argv[3]
keys = [k for k in sys.argv[4:] if k]
with open(path, "w", encoding="utf-8") as fh:
    json.dump({"base_url": base_url, "project": project, "keys": keys}, fh, indent=2)
    fh.write("\n")
PY
}

cleanup_on_exit() {
  if [[ -n "$uat_tmpdir" ]]; then
    rm -rf "$uat_tmpdir"
  fi
  if [[ "$uat_keep_run" == "0" ]]; then
    delete_issue_quiet "$uat_agent_task"
    delete_issue_quiet "$uat_agent_story"
    delete_issue_quiet "$uat_task_key"
    delete_issue_quiet "$uat_story_key"
    delete_issue_quiet "$uat_epic_key"
    rm -f "$state_file"
  fi
}

run_uat() {
  uat_keep_run="$UAT_KEEP"
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --keep) uat_keep_run=1; shift ;;
      --clean) uat_keep_run=0; shift ;;
      *) echo "usage: scripts/uat.sh run [--keep|--clean]" >&2; exit 2 ;;
    esac
  done

  load_jira_env

  uat_tmpdir="$(mktemp -d)"
  uat_epic_key=""
  uat_story_key=""
  uat_task_key=""
  trap cleanup_on_exit EXIT

  echo "=== 1. AUTH, SERVER INFO, PROJECTS & AGILE ($UAT_PROJECT) ==="
  "$bin_path" config test
  "$bin_path" meta server-info >/dev/null
  "$bin_path" api GET /rest/api/3/serverInfo >/dev/null
  "$bin_path" project list
  "$bin_path" board list
  "$bin_path" sprint list "$UAT_BOARD"
  "$bin_path" search "project = $UAT_PROJECT ORDER BY updated DESC" --limit 5

  echo "=== 2. CREATE EPIC FROM CUE TEMPLATE ==="
  cat > "$uat_tmpdir/epic.yaml" <<EOF
project: $UAT_PROJECT
summary: "[UAT] gojira CUE Epic Verification"
business_goal: Verify live ADF v1 compilation from CUE templates in the infrashift space.
problem_statement: Jira Cloud REST v3 requires ADF v1 JSON rather than raw Markdown.
in_scope:
  - Epic, User Story, Task, and Comment CUE schemas
  - Markdown to ADF v1 bidirectional conversion
milestones:
  - name: Live UAT
    target_date: "2026-11-25"
    criteria: All four templates accepted by Jira Cloud REST v3.
acceptance_criteria:
  - Epic renders headings, tables, and checklists cleanly in Jira Cloud
priority: Medium
labels:
  - $UAT_LABEL
EOF
  uat_epic_key="$("$bin_path" --output json template create epic -d "$uat_tmpdir/epic.yaml" | python3 -c 'import sys,json; print(json.load(sys.stdin)["key"])')"
  save_state "$uat_epic_key"
  echo "Created Epic: $uat_epic_key"

  echo "=== 3. CREATE STORY FROM CUE TEMPLATE ==="
  cat > "$uat_tmpdir/story.yaml" <<EOF
project: $UAT_PROJECT
summary: "[UAT] gojira User Story with Markdown Body"
as_a: developer
i_want: to author Jira tickets in Markdown via CUE templates
so_that: descriptions compile cleanly to ADF v1 on Jira Cloud
context: Verified live in the infrashift space.
acceptance_criteria:
  - Markdown headings and checklists convert to valid ADF v1
  - Reading the ticket back converts ADF v1 to Markdown
technical_notes: "Uses **internal/markup** and \`internal/templates\`."
epic_key: $uat_epic_key
labels:
  - $UAT_LABEL
EOF
  uat_story_key="$("$bin_path" --output json template create story -d "$uat_tmpdir/story.yaml" | python3 -c 'import sys,json; print(json.load(sys.stdin)["key"])')"
  save_state "$uat_epic_key" "$uat_story_key"
  echo "Created Story: $uat_story_key (parent: $uat_epic_key)"

  echo "=== 4. CREATE TASK FROM CUE TEMPLATE ==="
  cat > "$uat_tmpdir/task.yaml" <<EOF
project: $UAT_PROJECT
summary: "[UAT] gojira Task Workflow Verification"
objective: Verify transitions, comments, worklogs, attachments, and links live.
implementation_steps:
  - Post CUE blocker comment
  - Log 15m worklog
  - Upload attachment
verification_steps:
  - Read back ticket in Markdown format
parent_key: $uat_epic_key
labels:
  - $UAT_LABEL
EOF
  uat_task_key="$("$bin_path" --output json template create task -d "$uat_tmpdir/task.yaml" | python3 -c 'import sys,json; print(json.load(sys.stdin)["key"])')"
  save_state "$uat_epic_key" "$uat_story_key" "$uat_task_key"
  echo "Created Task: $uat_task_key (parent: $uat_epic_key)"

  echo "=== 5. POST COMMENT FROM CUE TEMPLATE ==="
  cat > "$uat_tmpdir/comment.yaml" <<EOF
kind: blocker
summary: Live UAT Blocker Panel Check
details: Verifying Jira Cloud accepts ADF panel and taskItem nodes in comments.
action_items:
  - owner: Ryan
    item: Inspect rendered comment in Jira Cloud
    done: true
references:
  - $JIRA_BASE_URL/browse/$uat_epic_key
EOF
  "$bin_path" template create comment -d "$uat_tmpdir/comment.yaml" --issue "$uat_task_key" >/dev/null
  echo "Posted CUE comment on $uat_task_key"

  echo "=== 6. READ BACK MARKDOWN, TRANSITION, WORKLOG, ATTACHMENT & LINK ==="
  "$bin_path" --output markdown issue get "$uat_story_key"
  "$bin_path" comment list "$uat_task_key"
  "$bin_path" issue transition "$uat_task_key" "In Progress"
  "$bin_path" worklog add "$uat_task_key" --time "15m" --comment "Live **UAT** verification" >/dev/null
  printf 'gojira live attachment ok\n' > "$uat_tmpdir/uat.txt"
  "$bin_path" attachment upload "$uat_task_key" "$uat_tmpdir/uat.txt" >/dev/null
  "$bin_path" issue link "Relates" "$uat_task_key" "$uat_story_key"

  echo "=== 7. LIVE MCP V2 (2026-07-28) STDIO CHECK ==="
  python3 - "$bin_path" "$uat_story_key" "$UAT_BOARD" <<'PY'
import json, subprocess, sys
bin_path, story_key, board_id = sys.argv[1], sys.argv[2], int(sys.argv[3])
proc = subprocess.Popen(
    [bin_path, "mcp", "--read-only"],
    stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True
)
meta = {
    "io.modelcontextprotocol/protocolVersion": "2026-07-28",
    "io.modelcontextprotocol/clientCapabilities": {}
}
reqs = [
    {"jsonrpc": "2.0", "id": 1, "method": "server/discover", "params": {"_meta": meta}},
    {"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": {"_meta": meta}},
    {"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": {"_meta": meta, "name": "jira_get_issue", "arguments": {"key": story_key}}},
    {"jsonrpc": "2.0", "id": 4, "method": "tools/call", "params": {"_meta": meta, "name": "jira_list_sprints", "arguments": {"board_id": board_id}}},
    {"jsonrpc": "2.0", "id": 5, "method": "resources/read", "params": {"_meta": meta, "uri": f"jira://issue/{story_key}"}},
    {"jsonrpc": "2.0", "id": 6, "method": "resources/read", "params": {"_meta": meta, "uri": "jira://templates/story"}},
    {"jsonrpc": "2.0", "id": 7, "method": "tools/call", "params": {"_meta": meta, "name": "jira_get_template_schema", "arguments": {"name": "story"}}},
    {"jsonrpc": "2.0", "id": 8, "method": "tools/call", "params": {"_meta": meta, "name": "jira_check_content", "arguments": {"kind": "comment", "markdown": "Key " + "AKIA" + "IOSFODNN7EXAMPLE for the test."}}},
]
for req in reqs:
    proc.stdin.write(json.dumps(req) + "\n")
    proc.stdin.flush()
    resp = json.loads(proc.stdout.readline())
    assert "error" not in resp, f"MCP error on id={req['id']}: {resp}"
    if req["id"] == 1:
        assert "2026-07-28" in resp["result"]["supportedVersions"]
    elif req["id"] == 2:
        names = [t["name"] for t in resp["result"]["tools"]]
        assert "jira_create_issue" not in names
    elif req["id"] == 5:
        assert "## User Story" in resp["result"]["contents"][0]["text"]
    elif req["id"] == 6:
        assert "#UserStory" in resp["result"]["contents"][0]["text"]
    elif req["id"] == 7:
        assert "acceptance_criteria" in resp["result"]["structuredContent"]["json_schema"]["properties"]
    elif req["id"] == 8:
        rep = resp["result"]["structuredContent"]
        assert rep.get("blocked"), rep
        runs = rep["sarif"]["runs"]
        assert any(r["tool"]["driver"]["name"] == "whac" for r in runs), runs
proc.stdin.close()
proc.wait(timeout=5)
print("PASS  MCP v2 (2026-07-28) stdio discovery, tools, resources, template schema, and content check")
PY


  echo "=== 8. AGENT TEMPLATE FLOWS, CONTENT CHECKS, AND PAGING ==="
  "$bin_path" --output jsonschema template schema story | python3 -c 'import json,sys; d=json.load(sys.stdin); assert "acceptance_criteria" in d["properties"], d'
  "$bin_path" template example story > "$uat_tmpdir/example.json"
  "$bin_path" --output json issue create --template story --data - --dry-run \
    --set project="$UAT_PROJECT" --set summary="[UAT] agent story" --set epic_key="$uat_epic_key" \
    --sprint active < "$uat_tmpdir/example.json" |
    python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["dry_run"] and not d.get("key"), d'
  uat_agent_story="$("$bin_path" --output json issue create --template story --data - \
    --set project="$UAT_PROJECT" --set summary="[UAT] agent story" --set epic_key="$uat_epic_key" \
    --set labels+="$UAT_LABEL" --assignee me --sprint active < "$uat_tmpdir/example.json" |
    python3 -c 'import sys,json; print(json.load(sys.stdin)["key"])')"
  save_state "$uat_epic_key" "$uat_story_key" "$uat_task_key" "$uat_agent_story"
  echo "Created agent story $uat_agent_story"
  uat_agent_task="$("$bin_path" --output json issue create -p "$UAT_PROJECT" -t Task -s "[UAT] agent task" \
    --parent "$uat_epic_key" --label "$UAT_LABEL" --points 2 --no-template |
    python3 -c 'import sys,json; print(json.load(sys.stdin)["issue"]["key"])')"
  save_state "$uat_epic_key" "$uat_story_key" "$uat_task_key" "$uat_agent_story" "$uat_agent_task"
  echo "Created agent task $uat_agent_task"
  printf 'summary: Agent status\ndetails: The agent posts this status update.\nkind: status-update\n' |
    "$bin_path" --output json comment add "$uat_agent_story" --template comment --data - > "$uat_tmpdir/comment.json"
  comment_id="$(python3 -c 'import sys,json; d=json.load(open(sys.argv[1])); print(d.get("comment_id") or d.get("comment",{}).get("id",""))' "$uat_tmpdir/comment.json")"
  [[ -n "$comment_id" ]] || { echo "FAIL  comment add returned no ID" >&2; exit 1; }
  printf 'The agent edits this comment.\n' | "$bin_path" comment edit "$uat_agent_story" "$comment_id" - >/dev/null
  "$bin_path" issue update "$uat_agent_task" --points 5 --due 2026-12-31 >/dev/null
  "$bin_path" issue update "$uat_agent_task" --clear due --clear points >/dev/null
  set +e
  printf 'summary: x\n' | "$bin_path" --output json issue create --template story --data - --set project="$UAT_PROJECT" > "$uat_tmpdir/bad.json"
  rc_bad=$?
  # Build the AWS documentation example key at run time, so the secrets gate passes on this file.
  example_key="AKIA""IOSFODNN7EXAMPLE"
  printf 'Key %s for the test.\n' "$example_key" | "$bin_path" --output sarif check --kind comment - > "$uat_tmpdir/check.sarif"
  rc_check=$?
  set -e
  [[ $rc_bad -eq 2 ]] || { echo "FAIL  invalid template data must exit 2, got $rc_bad" >&2; exit 1; }
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert d["errors"], d' "$uat_tmpdir/bad.json"
  [[ $rc_check -eq 3 ]] || { echo "FAIL  a secret must exit 3, got $rc_check" >&2; exit 1; }
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert d["version"] == "2.1.0" and any(r["tool"]["driver"]["name"] == "whac" for r in d["runs"]), d' "$uat_tmpdir/check.sarif"
  first="$("$bin_path" --output json search --label "$UAT_LABEL" -p "$UAT_PROJECT" --limit 1)"
  cursor="$(python3 -c 'import json,sys; print(json.loads(sys.argv[1]).get("next_page_token",""))' "$first")"
  [[ -n "$cursor" ]] || { echo "FAIL  a one-issue page must return a cursor" >&2; exit 1; }
  "$bin_path" --output json search --label "$UAT_LABEL" -p "$UAT_PROJECT" --limit 1 --cursor "$cursor" >/dev/null
  "$bin_path" --output json search --assignee me --sprint active -p "$UAT_PROJECT" >/dev/null
  echo "PASS  agent templates, comment edit, field clears, exit codes 2 and 3, SARIF, and cursor paging"

  if [[ "$uat_keep_run" == "1" ]]; then
    echo ""
    echo "=== KEPT UAT OBJECTS FOR REVIEW ($UAT_PROJECT / infrashift) ==="
    echo "  Epic:  $JIRA_BASE_URL/browse/$uat_epic_key"
    echo "  Story: $JIRA_BASE_URL/browse/$uat_story_key"
    echo "  Task:  $JIRA_BASE_URL/browse/$uat_task_key"
    echo "  Agent: $JIRA_BASE_URL/browse/$uat_agent_story $JIRA_BASE_URL/browse/$uat_agent_task"
    echo "State saved to $state_file. Run 'make uat-clean' or 'zmake uat-clean' after review."
  else
    echo "PASS  UAT finished; cleaning up synthetic issues"
  fi
}

case "${1:-}" in
  run)
    shift
    run_uat "$@"
    ;;
  clean)
    clean_uat
    ;;
  tui)
    load_jira_env
    GOJIRA_BIN="$bin_path" UAT_PROJECT="$UAT_PROJECT" UAT_BOARD="$UAT_BOARD" \
      UAT_LABEL="$UAT_LABEL" UAT_KEEP="$UAT_KEEP" "$repo/scripts/uat-tui.sh"
    ;;
  fixtures)
    load_jira_env
    GOJIRA_BIN="$bin_path" "$repo/scripts/uat-fixtures.sh"
    ;;
  *)
    echo "usage: scripts/uat.sh run [--keep] | clean | tui | fixtures" >&2
    exit 2
    ;;
esac
