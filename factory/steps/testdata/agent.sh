#!/usr/bin/env bash
set -eu

# Logs stay beside the executable, outside the product and its commits.
printf '%s\n' "$PWD" >> "$0.calls"
printf '%s\n' "$@" > "$0.args"
if [ "$(wc -l < "$0.calls")" -gt 12 ]; then
    printf '%s\n' 'test agent: factory exceeded twelve calls' >&2
    exit 1
fi

if [ "${FACTORY_TEST_BAD_RESULT:-false}" = true ]; then
    printf '%s\n' 'I did some work, but have no JSON result.'
    exit 0
fi

result() {
    if [ -n "${FACTORY_TEST_CHATTER:-}" ]; then
        printf '%s\n' "$FACTORY_TEST_CHATTER"
    fi
    printf '%s\n' "$1"
}

plan=.factory/plan.md
mkdir -p .factory

if [ "${FACTORY_TEST_PROSE_PLAN:-false}" = true ]; then
    if [ ! -f "$plan" ]; then
        printf '%s\n' 'First do alpha. Afterwards do beta.' > "$plan"
        result '{"complete": false}'
        exit 0
    fi
    if grep -q '^First do alpha\.' "$plan"; then
        task=alpha
        printf '%s\n' 'Alpha is finished. Next do beta.' > "$plan"
    elif grep -q '^Alpha is finished\. Next do beta\.' "$plan"; then
        task=beta
        printf '%s\n' 'Alpha and beta are both finished.' > "$plan"
    else
        result '{"complete": true}'
        exit 0
    fi
else
    if [ ! -f "$plan" ]; then
        printf '%s\n' '- [ ] alpha' '- [ ] beta' > "$plan"
        result '{"complete": false}'
        exit 0
    fi
    task=$(sed -n 's/^- \[ \] //p' "$plan" | head -n 1)
    if [ -z "$task" ]; then
        result '{"complete": true}'
        exit 0
    fi
    sed -i "s/^- \[ \] $task$/- [x] $task/" "$plan"
fi

file="$task.txt"
if [ "${FACTORY_TEST_SENTINEL:-false}" = true ]; then file=SENTINEL; fi
printf 'Implemented %s\n' "$task" > "$file"
result "{\"complete\": false, \"task\": \"$task\"}"
