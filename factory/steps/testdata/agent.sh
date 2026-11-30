#!/usr/bin/env bash
set -eu

# A single harness can run any role; the prompt must identify that role.
# The production factory remains unaware of these test-only environment flags.
prompt="$*"
dir=$(dirname -- "$0")
printf '%s\n' "$PWD" >> "$0.calls"
printf '%s\n' "$@" > "$0.args"
case "$prompt" in
    *'Role: planner'*) role=planner ;;
    *'Role: doer'*) role=doer ;;
    *'Role: validator'*) role=validator ;;
    *) printf '%s\n' 'test harness: prompt must identify Role: planner, Role: doer, or Role: validator' >&2; exit 1 ;;
esac
if [ "$role" = doer ] && [ "${FACTORY_TEST_DOER_UNAVAILABLE:-false}" = true ]; then
    exec "$dir/missing-doer"
fi
export FACTORY_TEST_HARNESS="$0"
exec bash "$dir/$role.sh" "$@"
