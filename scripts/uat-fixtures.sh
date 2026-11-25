#!/usr/bin/env bash
# Create the fixed Jira objects that the live TUI tests need, and keep them.
# The objects are a company-managed project with the classic workflow, a
# Scrum board, a Kanban board, an active sprint, and sample issues. The
# classic workflow has transitions that ask for a resolution. The second
# project gives the board switcher a different project.
#
# scripts/uat.sh fixtures calls this script after it loads the Jira
# environment. The script creates only the objects that are missing, so you
# can run it again. It needs a Jira administrator account.
set -euo pipefail

bin_path="${MCP_JIRA_BIN:?set MCP_JIRA_BIN}"
project="${FIX_PROJECT:-OPS}"
project_name="${FIX_PROJECT_NAME:-mcp-jira UAT Ops}"
label="${FIX_LABEL:-mcp-jira-fixture}"
scrum_name="$project scrum board"
kanban_name="$project kanban board"
wf_scheme="mcp-jira UAT classic workflow"
resolve_summary="Resolve and reopen from the TUI tests"
type_scheme="mcp-jira UAT issue types"

api() {
  "$bin_path" api "$@"
}

# jq_py runs a Python expression on JSON from stdin. The expression gets the
# parsed value as d and the extra arguments as a.
jq_py() {
  local expr="$1"
  shift
  python3 -c "import json,sys
d=json.loads(sys.stdin.read() or 'null'); a=sys.argv[1:]
r=$expr
print('' if r is None else r)" "$@"
}

body() {
  python3 -c 'import json,sys; print(json.dumps(dict(zip(sys.argv[1::2], sys.argv[2::2]))))' "$@"
}

ensure_issue_type() {
  local name="$1" level="$2" id
  id="$(api GET /rest/api/3/issuetype | jq_py 'next((t["id"] for t in d if t["name"]==a[0] and "scope" not in t), None)' "$name")"
  if [[ -z "$id" ]]; then
    id="$(api POST /rest/api/3/issuetype -b "{\"name\":\"$name\",\"hierarchyLevel\":$level}" | jq_py 'd["id"]')"
    echo "Created issue type $name ($id)"
  else
    echo "Found issue type $name ($id)"
  fi
}

ensure_resolution() {
  local name="$1" desc="$2" id
  id="$(api GET /rest/api/3/resolution | jq_py 'next((r["id"] for r in d if r["name"]==a[0]), None)' "$name")"
  if [[ -z "$id" ]]; then
    id="$(api POST /rest/api/3/resolution -b "$(body name "$name" description "$desc")" | jq_py 'd["id"]')"
    echo "Created resolution $name ($id)"
  else
    echo "Found resolution $name ($id)"
  fi
}

ensure_project() {
  if api GET "/rest/api/3/project/$project" >/dev/null 2>&1; then
    echo "Found project $project"
    return 0
  fi
  local lead
  lead="$(api GET /rest/api/3/myself | jq_py 'd["accountId"]')"
  api POST /rest/api/3/project -b "$(body key "$project" name "$project_name" projectTypeKey software \
    leadAccountId "$lead" assigneeType UNASSIGNED \
    description "Fixed objects for the mcp-jira TUI tests. Do not delete.")" >/dev/null
  echo "Created project $project"
}

# ensure_schemes gives the project Epic, Story, Task, and Subtask, and the classic
# "jira" workflow, which asks for a resolution on resolve and close. Jira
# makes a simple workflow for a project without a template, so the script
# replaces it. A workflow change is easy only before the project has issues.
ensure_schemes() {
  local pid types wfs current
  pid="$(api GET "/rest/api/3/project/$project" | jq_py 'd["id"]')"
  types="$(api GET /rest/api/3/issuetypescheme | jq_py 'next((s["id"] for s in d["values"] if s["name"]==a[0]), None)' "$type_scheme")"
  if [[ -z "$types" ]]; then
    local ids
    ids="$(api GET /rest/api/3/issuetype | jq_py 'json.dumps([t["id"] for n in a for t in d if t["name"]==n and "scope" not in t])' Task Epic Story Subtask)"
    types="$(api POST /rest/api/3/issuetypescheme -b "{\"name\":\"$type_scheme\",\"issueTypeIds\":$ids,\"defaultIssueTypeId\":$(jq_py 'json.dumps(d[0])' <<<"$ids")}" | jq_py 'd["issueTypeSchemeId"]')"
    echo "Created issue type scheme $type_scheme ($types)"
  fi
  current="$(api GET /rest/api/3/issuetypescheme/project -q "projectId=$pid" | jq_py 'd["values"][0]["issueTypeScheme"]["id"] if d["values"] else None')"
  if [[ "$current" != "$types" ]]; then
    api PUT /rest/api/3/issuetypescheme/project -b "$(body issueTypeSchemeId "$types" projectId "$pid")" >/dev/null
    echo "Set issue type scheme $type_scheme ($types) on $project"
  fi
  wfs="$(api GET /rest/api/3/workflowscheme | jq_py 'next((str(s["id"]) for s in d["values"] if s["name"]==a[0]), None)' "$wf_scheme")"
  if [[ -z "$wfs" ]]; then
    wfs="$(api POST /rest/api/3/workflowscheme -b "$(body name "$wf_scheme" defaultWorkflow jira \
      description "Classic workflow with a resolution screen, for the mcp-jira TUI tests.")" | jq_py 'd["id"]')"
    echo "Created workflow scheme $wf_scheme ($wfs)"
  fi
  current="$(api GET /rest/api/3/workflowscheme/project -q "projectId=$pid" | jq_py 'str(d["values"][0]["workflowScheme"]["id"]) if d["values"] else None')"
  if [[ "$current" != "$wfs" ]]; then
    api PUT /rest/api/3/workflowscheme/project -b "$(body workflowSchemeId "$wfs" projectId "$pid")" >/dev/null
    echo "Set workflow scheme $wf_scheme ($wfs) on $project"
  fi
}

# ensure_admin_role puts the current user in the Administrators role of the
# fixture project. The default permission scheme gives the delete permission
# only to that role. The change applies to the fixture project only.
ensure_admin_role() {
  local me role
  me="$(api GET /rest/api/3/myself | jq_py 'd["accountId"]')"
  role="$(api GET "/rest/api/3/project/$project/role" | jq_py 'd.get("Administrators","").rsplit("/",1)[-1] or None')"
  [[ -n "$role" ]] || { echo "WARN  project $project has no Administrators role" >&2; return 0; }
  if [[ "$(api GET "/rest/api/3/project/$project/role/$role" |
    jq_py 'any(x.get("actorUser",{}).get("accountId")==a[0] for x in d.get("actors",[]))' "$me")" == "True" ]]; then
    echo "Found the current user in the $project Administrators role"
    return 0
  fi
  api POST "/rest/api/3/project/$project/role/$role" -b "{\"user\":[\"$me\"]}" >/dev/null
  echo "Added the current user to the $project Administrators role"
}

ensure_filter() {
  local name="$1" jql="$2" id
  id="$(api GET /rest/api/3/filter/search -q "filterName=$name" | jq_py 'next((f["id"] for f in d["values"] if f["name"]==a[0]), None)' "$name")"
  if [[ -z "$id" ]]; then
    id="$(api POST /rest/api/3/filter -b "$(body name "$name" jql "$jql")" | jq_py 'd["id"]')"
  fi
  echo "$id"
}

ensure_board() {
  local name="$1" type="$2" filter="$3" id
  id="$(api GET /rest/agile/1.0/board -q "name=$name" -q "projectKeyOrId=$project" | jq_py 'next((str(b["id"]) for b in d["values"] if b["name"]==a[0]), None)' "$name")"
  if [[ -z "$id" ]]; then
    id="$(api POST /rest/agile/1.0/board -b "{\"name\":\"$name\",\"type\":\"$type\",\"filterId\":$filter,\"location\":{\"type\":\"project\",\"projectKeyOrId\":\"$project\"}}" | jq_py 'd["id"]')"
    echo "Created board $name ($id)" >&2
  else
    echo "Found board $name ($id)" >&2
  fi
  echo "$id"
}

ensure_sprint() {
  local board="$1" id
  id="$(api GET "/rest/agile/1.0/board/$board/sprint" -q state=active | jq_py 'next((str(s["id"]) for s in d["values"]), None)')"
  if [[ -n "$id" ]]; then
    echo "Found active sprint $id" >&2
    echo "$id"
    return 0
  fi
  local start end
  start="$(date -u +%Y-%m-%dT%H:%M:%S.000Z)"
  end="$(date -u -d '+14 days' +%Y-%m-%dT%H:%M:%S.000Z)"
  id="$(api POST /rest/agile/1.0/sprint -b "{\"name\":\"$project Sprint 1\",\"originBoardId\":$board}" | jq_py 'd["id"]')"
  api POST "/rest/agile/1.0/sprint/$id" -b "{\"state\":\"active\",\"startDate\":\"$start\",\"endDate\":\"$end\"}" >/dev/null
  api POST /rest/agile/1.0/sprint -b "{\"name\":\"$project Sprint 2\",\"originBoardId\":$board}" >/dev/null
  echo "Created active sprint $id and a future sprint" >&2
  echo "$id"
}

# ensure_issue prints the key of the fixture issue with the summary. It
# creates the issue when it is missing. The first argument is a transition
# to run after the create, or "-" for none.
ensure_issue() {
  local move="$1" summary="$2" key
  shift 2
  key="$("$bin_path" --output json search "project = $project AND labels = $label AND summary ~ \"$summary\"" --limit 10 |
    jq_py 'next((i["key"] for i in d.get("issues") or [] if i["fields"]["summary"]==a[0]), None)' "$summary")"
  if [[ -n "$key" ]]; then
    echo "Found $key $summary" >&2
    echo "$key"
    return 0
  fi
  key="$("$bin_path" --output json issue create -p "$project" --label "$label" -s "$summary" "$@" |
    jq_py '(d or {}).get("key") or (d or {}).get("issue",{}).get("key")')"
  [[ -n "$key" ]] || { echo "FAIL  could not create $summary" >&2; exit 1; }
  if [[ "$move" != "-" ]]; then
    "$bin_path" issue transition "$key" "$move" --resolution Done >/dev/null 2>&1 ||
      "$bin_path" issue transition "$key" "$move" >/dev/null
  fi
  echo "Created $key $summary" >&2
  echo "$key"
}

ensure_issues() {
  local epic story
  epic="$(ensure_issue - "Harden the backup service" -t Epic \
    --description "Make the backup service safe to run without an operator.")"
  story="$(ensure_issue "Start Progress" "Page the on-call engineer when a backup fails" -t Story --parent "$epic" \
    --assignee me --sprint active --priority High \
    --description "As the on-call engineer, I want a page when a backup fails, so that I can start a restore check.")"
  ensure_issue - "Rotate the backup bucket keys" -t Task --parent "$epic" --assignee me --sprint active \
    --description "Rotate the keys and record the date in the runbook." >/dev/null
  ensure_issue "Resolve Issue" "Write the restore runbook" -t Task --parent "$epic" --sprint active \
    --description "Write the steps to restore one database from a backup." >/dev/null
  ensure_issue - "Add the pager webhook" -t Subtask --parent "$story" --assignee me >/dev/null
  ensure_issue - "Show the backup age on the ops dashboard" -t Story --parent "$epic" \
    --description "As an operator, I want to see the age of the last backup." >/dev/null
  ensure_issue - "Remove the old alert rules" -t Task --priority Low \
    --description "Remove the alert rules that no team uses." >/dev/null
  ensure_issue - "$resolve_summary" -t Task \
    --description "The live TUI test resolves this task with the form and then reopens it. Keep it open." >/dev/null
}

echo "=== FIXTURES 1. ISSUE TYPES AND RESOLUTIONS ==="
ensure_issue_type Task 0
ensure_issue_type Subtask -1
ensure_resolution "Won't Do" "The team decided not to do this work."
ensure_resolution Duplicate "Another issue records this work."

echo "=== FIXTURES 2. PROJECT, FILTERS, AND BOARDS ==="
ensure_project
ensure_schemes
ensure_admin_role
filter="$(ensure_filter "$project fixture board" "project = $project ORDER BY Rank ASC")"
scrum_id="$(ensure_board "$scrum_name" scrum "$filter")"
kanban_id="$(ensure_board "$kanban_name" kanban "$filter")"
sprint_id="$(ensure_sprint "$scrum_id")"

echo "=== FIXTURES 3. SAMPLE ISSUES ==="
export JIRA_PROJECT="$project" JIRA_BOARD_ID="$scrum_id"
ensure_issues

echo "PASS  fixtures ready: project $project, Scrum board $scrum_id (sprint $sprint_id), Kanban board $kanban_id, label $label"
