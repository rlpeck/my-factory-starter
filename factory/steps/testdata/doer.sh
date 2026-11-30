#!/usr/bin/env bash
role=doer
source "$(dirname -- "$0")/common.sh"
if [ "${FACTORY_TEST_DOER_ENABLED:-false}" != true ]; then
    printf '%s\n' 'test harness: doer is not configured' >&2
    exit 1
fi
task=$(next_task)
if [ -z "$task" ]; then
    printf '%s\n' 'test harness: doer called with no unfinished task' >&2
    exit 1
fi
# Only findings actually passed in the prompt can be recorded and addressed.
if [[ "$prompt" == *"$finding"* ]] && [ "${FACTORY_TEST_PROSE_PLAN:-false}" != true ]; then
    if ! grep -Fq "$finding" "$plan"; then
        sed -i "/^- \[ \] $task$/a\  - [x] $finding" "$plan"
    fi
fi
file="$task.txt"
if [ "${FACTORY_TEST_SENTINEL:-false}" = true ]; then file=SENTINEL; fi
printf 'Implemented %s, attempt %s\n' "$task" "$count" > "$file"
printf 'Seed: %s\n' "$seed" >> "$file"
# The doer never marks the parent task done and does not decide completion.
result "{\"task\": \"$task\"}"
