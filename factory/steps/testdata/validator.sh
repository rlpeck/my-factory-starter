#!/usr/bin/env bash
role=validator
source "$(dirname -- "$0")/common.sh"
if [ "${FACTORY_TEST_BAD_RESULT:-false}" = true ]; then
    printf '%s\n' 'I checked the work, but have no JSON result.'
    exit 0
fi
case "${FACTORY_TEST_VALIDATOR_MODE:-}" in
    always) satisfied=true ;;
    first) if [ "$count" -eq 1 ]; then satisfied=false; else satisfied=true; fi ;;
    never) satisfied=false ;;
    *) printf '%s\n' 'test harness: validator is not configured' >&2; exit 1 ;;
esac
# A validator reports; it writes neither the plan nor product files.
if [ "$satisfied" = true ]; then result '{"satisfied": true, "findings": []}'
else result "{\"satisfied\": false, \"findings\": [\"$finding\"]}"
fi
