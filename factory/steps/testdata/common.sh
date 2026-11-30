# Sourced by each of the three test machines.
set -eu
harness="$FACTORY_TEST_HARNESS"
prompt="$*"
printf '%s\n' "$role" >> "$(dirname -- "$harness")/sequence.calls"
printf '%s\n' "$PWD" >> "$harness.$role.calls"
printf '%s\n' "$@" > "$harness.$role.args"
count=$(wc -l < "$harness.$role.calls")
printf '%s\n' "$@" > "$harness.$role.args.$count"
if [ "$count" -gt 40 ]; then
    printf 'test harness: too many calls to %s\n' "$role" >&2
    exit 1
fi
seed=$(printf '%s\n' "$@" | sed -n 's/^Seed: //p' | head -n 1)
plan=$(printf '%s\n' "$prompt" | sed -n 's/^Plan: //p' | head -n 1)
run_folder=$(printf '%s\n' "$prompt" | sed -n 's/^Run folder: //p' | head -n 1)
[ -n "$plan" ] && [ -n "$run_folder" ]
printf '%s invocation %s\n' "$role" "$count" >> "$run_folder/notes.log"
finding='Extract core logic from terminal input.'

result() {
    if [ "$role" = validator ] && [ -n "${FACTORY_TEST_CHATTER:-}" ]; then
        printf '%s\n' "$FACTORY_TEST_CHATTER"
    fi
    printf '%s\n' "$1"
}

next_task() {
    if [ "${FACTORY_TEST_PROSE_PLAN:-false}" = true ]; then
        if grep -q '^First do alpha\.' "$plan"; then printf 'alpha\n'
        elif grep -q '^Alpha is finished\. Next do beta\.' "$plan"; then printf 'beta\n'
        fi
    else
        sed -n 's/^- \[ \] //p' "$plan" | head -n 1
    fi
}

mark_done() {
    if [ "${FACTORY_TEST_PROSE_PLAN:-false}" = true ]; then
        if [ "$task" = alpha ]; then printf '%s\n' 'Alpha is finished. Next do beta.' > "$plan"
        else printf '%s\n' 'Alpha and beta are both finished.' > "$plan"
        fi
    else
        sed -i "s/^- \[ \] $task$/- [x] $task/" "$plan"
    fi
}
