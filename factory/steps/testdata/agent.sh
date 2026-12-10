#!/usr/bin/env bash
set -eu

# Simulate Pi's explicit context loading. Reject calls that would discover
# instructions elsewhere, or use another machine's configuration.
dir=$(dirname -- "$0")
harness="${FACTORY_TEST_ACP_HARNESS:-$0}"
printf '%s\n' "$PWD" >> "$harness.calls"
printf '%s\n' "$@" > "$harness.args"
role=$(basename -- "${PI_CODING_AGENT_DIR:-missing}")
case "$role" in planner|doer|validator) ;; *) exit 1 ;; esac
runtime_plan=$(printf '%s\n' "$@" | sed -n 's/^Plan: //p' | head -n 1)
line_dir=$(dirname -- "$(dirname -- "$(dirname -- "$runtime_plan")")")
expected=$(cd "$line_dir/machines/$role" && pwd)
[ "$PI_CODING_AGENT_DIR" = "$expected" ]
no_context=false
instructions=
previous=
model=
for argument in "$@"; do
    if [ "$argument" = --no-context-files ]; then no_context=true; fi
    if [ "$previous" = --append-system-prompt ]; then instructions=$argument; fi
    if [ "$previous" = --model ]; then model=$argument; fi
    previous=$argument
done
[ "$no_context" = true ]
[ "$instructions" = "$expected/AGENTS.md" ]
[ "$model" = fixture-model ]
printf '%s\n' "$PI_CODING_AGENT_DIR" > "$harness.$role.config-dir"
if [ -f "$expected/auth.json" ]; then
    grep -Fq "\"test_login\":\"$role\"" "$expected/auth.json"
    method=login
else
    [ "${ANTHROPIC_API_KEY:-}" = fixture-api-key ]
    method=api-key
fi
printf '%s\n' "$method" > "$harness.$role.auth-method"
case "$(cat "$instructions")" in
    *"Role: $role"*) ;;
    *) printf '%s\n' 'test harness: wrong machine instructions' >&2; exit 1 ;;
esac
if [ "$role" = doer ] && [ "${FACTORY_TEST_DOER_UNAVAILABLE:-false}" = true ]; then
    exec "$dir/missing-doer"
fi
export FACTORY_TEST_HARNESS="$harness"
exec bash "$dir/$role.sh" "$@" "$(cat "$instructions")"
