#!/usr/bin/env bash
role=planner
source "$(dirname -- "$0")/common.sh"
mkdir -p "$(dirname -- "$plan")"
if [ ! -f "$plan" ]; then
    if [ "${FACTORY_TEST_PROSE_PLAN:-false}" = true ]; then
        printf '%s\n' 'First do alpha. Afterwards do beta.' > "$plan"
    else
        printf '%s\n' '- [ ] alpha' '- [ ] beta' > "$plan"
    fi
    result '{"complete": false}'
    exit 0
fi

task=$(next_task)
if [ -n "$task" ]; then
    file="$task.txt"
    if [ "${FACTORY_TEST_SENTINEL:-false}" = true ]; then file=SENTINEL; fi
    prefix=$(git rev-parse --show-prefix)
    # Only committed work permits the planner to mark a task done.
    if git cat-file -e "HEAD:$prefix$file" 2>/dev/null; then mark_done; fi
fi
if [ -z "$(next_task)" ]; then result '{"complete": true}'
else result '{"complete": false}'
fi
