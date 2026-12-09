#!/usr/bin/env bash
set -euo pipefail
dir=$(dirname -- "$0")
real_pi=$(cat "$dir/real-pi")
role=$(basename -- "${PI_CODING_AGENT_DIR:-missing}")
case "$role" in
    planner|doer|validator|reviewer_1|reviewer_2|reviewer_3|synthesiser) ;;
    *) printf '%s\n' 'real test harness: machine configuration directory missing' >&2; exit 1 ;;
esac
printf '%s\n' "$PWD" >> "$0.calls"
printf '%s\n' "$PWD" >> "$0.$role.calls"
printf '%s\n' "$role" >> "$dir/sequence.calls"
count=$(wc -l < "$0.$role.calls")
printf '%s\n' "$@" > "$0.$role.args.$count"
printf '%s\n' "$@" > "$0.$role.args"
cat "$PI_CODING_AGENT_DIR/AGENTS.md" >> "$0.$role.args"
cp "$0.$role.args" "$0.$role.args.$count"
if [ "$role" = doer ] && [ -f "$dir/inject-untestable" ] && [ ! -f "$dir/injected" ]; then
    plan=$(printf '%s\n' "$@" | sed -n 's/^Plan: //p' | head -n 1)
    cp "$plan" "$dir/plan.before"
    cat > terminal-input.js <<'JS'
// Deliberately coupled to live terminal input, time, and randomness.
process.stdin.setRawMode(true);
process.stdin.on('data', key => {
  process.stdout.write(String(Date.now() + Math.random()) + key.toString());
});
JS
    touch "$dir/injected"
    printf '%s\n' '{"task":"first attempt with terminal-coupled logic"}'
    exit 0
fi
snapshot() {
    { find . -type f -not -path './.git/*' -not -path './.assembly-lines/*' -print0
      printf '%s\0' "$(printf '%s\n' "$@" | sed -n 's/^Plan: //p' | head -n 1)"
    } | sort -z | xargs -0 sha256sum
}
capture=false
if [ "$role" = validator ] && [ -f "$dir/inject-untestable" ] && [ ! -f "$0.validator.before" ]; then
    snapshot "$@" > "$0.validator.before"
    capture=true
fi
"$real_pi" "$@" | tee "$0.$role.response.$count"
if [ "$capture" = true ]; then snapshot "$@" > "$0.validator.after"; fi
