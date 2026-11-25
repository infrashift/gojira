#!/usr/bin/env bash
# Fake whac or lexiscope for the contentcheck tests.
# The first argument names the variable prefix: WHAC or LEX.
# FAKE_<P>_SARIF is a fixture to print. FAKE_<P>_EXIT is the exit status.
# FAKE_<P>_ABS prints the fixture URI as an absolute path.
# FAKE_<P>_SLEEP waits. FAKE_<P>_FLOOD writes without end.
# FAKE_<P>_ARGS records the arguments. FAKE_<P>_COPY copies the input file.
set -eu
prefix="$1"
shift
get() {
  local name="FAKE_${prefix}_$1"
  printf '%s' "${!name:-}"
}
args_file="$(get ARGS)"
if [ -n "$args_file" ]; then
  printf '%s\n' "$@" > "$args_file"
fi
copy="$(get COPY)"
if [ -n "$copy" ]; then
  input="${*: -1}"
  cp "$input" "$copy"
  stat -c '%a' "$input" > "$copy.mode"
  stat -c '%a' . > "$copy.dirmode"
  pwd > "$copy.dir"
fi
if [ -n "$(get SLEEP)" ]; then
  exec sleep "$(get SLEEP)"
fi
if [ -n "$(get FLOOD)" ]; then
  exec yes '{"version":"2.1.0"}'
fi
fixture="$(get SARIF)"
if [ -n "$fixture" ]; then
  if [ -n "$(get ABS)" ]; then
    sed "s#\"uri\": \"content.md\"#\"uri\": \"${PWD}/content.md\"#" "$fixture"
  else
    cat "$fixture"
  fi
fi
if [ -n "$(get STDERR)" ]; then
  printf '%s\n' "$(get STDERR)" >&2
fi
code="$(get EXIT)"
exit "${code:-0}"
