#!/usr/bin/env bash
# Drive the TUI in tmux against a live Jira site and check the results with
# the CLI. scripts/uat.sh tui calls this script after it loads the Jira
# environment. The script creates issues with the UAT label and deletes them
# at the end, unless UAT_KEEP=1. Stage 8 needs the fixture project from
# scripts/uat.sh fixtures. That stage resolves a fixture task and then reopens
# it, so it creates and deletes nothing in the fixture project. The script
# skips the stage when the fixture task is missing.
set -euo pipefail

bin_path="${GOJIRA_BIN:?set GOJIRA_BIN}"
project="${UAT_PROJECT:?set UAT_PROJECT}"
board="${UAT_BOARD:?set UAT_BOARD}"
label="${UAT_LABEL:-gojira-uat}"
keep="${UAT_KEEP:-0}"
ops_project="${UAT_OPS_PROJECT:-OPS}"
session="gojira-uat-$$"
tmpdir="$(mktemp -d)"
epic_key=""
story_key=""
ops_key=""

finish() {
  tmux kill-session -t "$session" 2>/dev/null || true
  [[ -n "$ops_key" ]] && reopen "$ops_key"
  if [[ "$keep" != "1" ]]; then
    [[ -n "$story_key" ]] && "$bin_path" issue delete "$story_key" >/dev/null 2>&1 || true
    [[ -n "$epic_key" ]] && "$bin_path" issue delete "$epic_key" >/dev/null 2>&1 || true
  fi
  rm -rf "$tmpdir"
}
trap finish EXIT

fail() {
  echo "FAIL  $1" >&2
  tmux capture-pane -t "$session" -p >&2 2>/dev/null || true
  exit 1
}

keys() {
  tmux send-keys -t "$session" "$@"
  sleep 0.4
}

text() {
  tmux send-keys -t "$session" -l "$1"
  sleep 0.3
}

screen() {
  tmux capture-pane -t "$session" -p
}

wait_for() {
  local want="$1" tries=0
  while ! screen | grep -qF -- "$want"; do
    tries=$((tries + 1))
    [[ $tries -le 40 ]] || fail "screen never showed: $want"
    sleep 0.5
  done
}

# to_list presses escape until the TUI leaves the issue screens. The tab line
# shows "◂ KEY" while an issue screen is open.
to_list() {
  local tries=0
  while screen | sed -n 2p | grep -qF "◂"; do
    tries=$((tries + 1))
    [[ $tries -le 10 ]] || fail "the TUI did not go back to the list"
    keys Escape
    sleep 0.5
  done
}

# settle waits for the reload after a board switch or a write.
settle() {
  sleep 3
  wait_for "synced"
}

# click sends a left click at column x and row y (both from 1) as SGR mouse codes.
click() {
  tmux send-keys -t "$session" -l $'\e[<0;'"$1;$2"'M'
  tmux send-keys -t "$session" -l $'\e[<0;'"$1;$2"'m'
  sleep 0.6
}

# wait_search waits until Jira search returns an issue for the JQL.
wait_search() {
  local jql="$1" tries=0 out
  while true; do
    out="$("$bin_path" --output json search "$jql" --limit 5 |
      python3 -c 'import json,sys; d=json.load(sys.stdin); print(d["issues"][0]["key"] if d.get("issues") else "")')"
    if [[ -n "$out" ]]; then
      echo "$out"
      return 0
    fi
    tries=$((tries + 1))
    [[ $tries -le 30 ]] || return 1
    sleep 1
  done
}

# status_of prints "status/resolution" for the issue.
status_of() {
  "$bin_path" --output json issue get "$1" |
    python3 -c 'import json,sys; f=json.load(sys.stdin)["fields"]; print(f["status"]["name"] + "/" + ((f.get("resolution") or {}).get("name") or ""))'
}

# reopen moves a resolved or closed fixture task back to an open status.
reopen() {
  case "$(status_of "$1")" in
    Resolved/* | Closed/*) "$bin_path" issue transition "$1" "Reopen Issue" >/dev/null 2>&1 || true ;;
  esac
}

json_key() {
  python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("key") or d.get("issue",{}).get("key",""))'
}

echo "=== TUI 1. CREATE A UAT EPIC WITH THE CLI ==="
cat > "$tmpdir/epic.yaml" <<EOF
project: $project
summary: "[UAT] TUI epic"
business_goal: Give the TUI UAT a parent epic.
problem_statement: The TUI create flow needs an epic for the parent field.
in_scope:
  - TUI create flow
milestones:
  - name: TUI UAT
    target_date: "2026-12-31"
    criteria: The story shows under the epic.
acceptance_criteria:
  - The TUI creates a story under this epic
labels:
  - $label
EOF
epic_key="$("$bin_path" --output json template create epic --data "$tmpdir/epic.yaml" | json_key)"
[[ -n "$epic_key" ]] || fail "epic create returned no key"
echo "Created epic $epic_key"
wait_search "key = $epic_key" >/dev/null || fail "search never showed $epic_key"

echo "=== TUI 2. START THE TUI IN TMUX ==="
tmux new-session -d -s "$session" -x 140 -y 44 \
  "env JIRA_PROJECT=$project JIRA_BOARD_ID=$board $bin_path tui; sleep 30"
wait_for "synced"

echo "=== TUI 3. OPEN THE EPIC AND CREATE A STORY FROM THE TEMPLATE ==="
keys ':'
keys C-u
text "key = $epic_key"
keys Enter
wait_for "Search  1 issues"
keys Enter
wait_for "Description"
keys n
text "from template story"
keys Enter
wait_for "New Story (story)"
keys Tab; text "[UAT] TUI story from template"
keys Tab; text "lead"
keys Tab; text "a story from the TUI"
keys Tab; text "the TUI UAT can check it"
keys Tab
keys Tab; text "The story shows under the epic"
keys Tab
keys Tab
keys Tab; text "3"
keys Tab; text "$label"
keys C-s
wait_for "Jira fields for the new Story"
keys C-s
wait_for "Preview"
screen | grep -qF "whac and lexiscope found nothing" || echo "NOTE  the content checks reported findings"
keys Enter
sleep 4

story_key="$(wait_search "project = $project AND parent = $epic_key AND labels = $label")" || fail "the TUI story did not reach Jira"
echo "PASS  the TUI created $story_key under $epic_key"

echo "=== TUI 4. POST A COMMENT FROM THE ISSUE SCREEN ==="
keys Escape
to_list
keys ':'
keys C-u
text "key = $story_key"
keys Enter
wait_for "Search  1 issues · key = $story_key"
keys Enter
wait_for "Comments (0)"
keys c
keys Enter
wait_for "Comment on $story_key"
text "The TUI UAT posts this comment."
keys C-s
wait_for "Preview"
keys Enter
wait_for "Comments (1)"
echo "PASS  the TUI posted a comment on $story_key"

echo "=== TUI 5. FILTER THE MY WORK TAB ==="
keys Escape
to_list
keys 1
keys f
keys Enter
wait_for "Filter by assignee"
keys Enter
sleep 2
keys F
echo "PASS  filter menu and clear"

echo "=== TUI 6. SWITCH THE BOARD ==="
keys b
wait_for "Switch board"
keys Enter
wait_for "Switched to board"
sleep 2
screen | head -1 | grep -qF "$project" || fail "the header lost the project after the board switch"
echo "PASS  board switch"

echo "=== TUI 7. TRANSITION CHOOSER ==="
keys ':'
keys C-u
text "key = $story_key"
keys Enter
wait_for "Search  1 issues · key = $story_key"
keys s
wait_for "Move $story_key"
keys Escape
echo "PASS  transition chooser"

echo "=== TUI 8. SWITCH TO THE FIXTURE PROJECT AND RESOLVE AN ISSUE ==="
ops_key="$("$bin_path" --output json search \
  "project = $ops_project AND labels = gojira-fixture AND summary ~ \"Resolve and reopen from the TUI tests\"" --limit 1 2>/dev/null |
  python3 -c 'import json,sys; d=json.load(sys.stdin); print(d["issues"][0]["key"] if d.get("issues") else "")' || true)"
if [[ -n "$ops_key" ]]; then
  reopen "$ops_key"
  keys b
  wait_for "Switch board"
  text "$ops_project kanban"
  keys Enter
  wait_for "Switched to board $ops_project kanban board"
  settle
  keys b
  wait_for "Switch board"
  text "$ops_project scrum"
  keys Enter
  wait_for "Switched to board $ops_project scrum board"
  settle
  screen | head -1 | grep -qF "$ops_project" || fail "the header does not show $ops_project"
  keys ':'
  keys C-u
  text "key = $ops_key"
  keys Enter
  wait_for "Search  1 issues · key = $ops_key"
  keys s
  wait_for "asks for a resolution"
  text "Resolve"
  keys Enter
  wait_for "Move $ops_key → Resolved"
  keys C-s
  wait_for "Choose one option."
  text "won"
  keys Enter
  keys Tab
  text "The TUI UAT resolves this task."
  keys C-s
  wait_for "Moved $ops_key → Resolve Issue (Won't Do)"
  got="$(status_of "$ops_key")"
  [[ "$got" == "Resolved/Won't Do" ]] || fail "Jira shows $got for $ops_key, not Resolved/Won't Do"
  reopen "$ops_key"
  [[ "$(status_of "$ops_key")" == "Reopened/" ]] || fail "$ops_key did not reopen"
  echo "PASS  cross-project board switch and resolution form ($ops_key $got, then reopened)"
else
  echo "SKIP  the fixture task in $ops_project is missing; run scripts/uat.sh fixtures"
fi

echo "=== TUI 9. MOUSE CLICKS ==="
to_list
tab_x="$(screen | sed -n 2p | python3 -c 'import sys; l=sys.stdin.read(); print(l.index("4 Epics") + 2)')"
click "$tab_x" 2
wait_for "Epics  "
row_y="$(screen | grep -n -m1 -E '^ [A-Z][A-Z0-9]+-[0-9]+ ' | cut -d: -f1)"
[[ -n "$row_y" ]] || fail "the Epics tab shows no issue row"
row_key="$(screen | sed -n "${row_y}p" | awk '{print $1}')"
click 3 "$row_y"
click 3 "$row_y"
wait_for "◂ $row_key"
keys Escape
to_list
echo "PASS  a tab click and a row click open $row_key"

keys q
tmux kill-session -t "$session" 2>/dev/null || true

echo "=== TUI 10. 80x24 SCREEN FITS ==="
tmux new-session -d -s "$session" -x 80 -y 24 \
  "env JIRA_PROJECT=$project JIRA_BOARD_ID=$board $bin_path tui; sleep 30"
wait_for "synced"
screen | head -1 | grep -qF "gojira" || fail "the header scrolled off an 80x24 terminal"
[[ "$(screen | wc -l)" -le 24 ]] || fail "the screen is taller than 24 rows"
keys q
echo "PASS  80x24 screen fits"
echo "PASS  TUI UAT finished"
