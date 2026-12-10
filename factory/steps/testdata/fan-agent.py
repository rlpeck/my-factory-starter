#!/usr/bin/env python3
"""External machine double; never used by the production factory."""
import json
import os
from pathlib import Path
import sys
import socket

config = Path(os.environ['PI_CODING_AGENT_DIR'])
role = config.name
assert role in ('reviewer_1', 'reviewer_2', 'reviewer_3', 'synthesiser')
assert config.parents[3] == Path.cwd()
args = sys.argv[1:]
assert '--no-context-files' in args
assert args[args.index('--append-system-prompt') + 1] == str(config / 'AGENTS.md')
assert args[args.index('--model') + 1] == json.loads((config / 'machine.json').read_text())['model']
assert json.loads((config / 'auth.json').read_text())['test_login'] == role
instructions = (config / 'AGENTS.md').read_text()
prompt = args[-1]
harness = os.environ.get('FACTORY_TEST_ACP_HARNESS', sys.argv[0])
base = Path(harness + '.' + role)
with Path(str(base) + '.calls').open('a') as stream:
    stream.write(str(Path.cwd()) + '\n')
count = len(Path(str(base) + '.calls').read_text().splitlines())
Path(str(base) + f'.args.{count}').write_text(prompt + '\n' + instructions)
Path(str(base) + f'.runtime.{count}').write_text(prompt)
with (Path(sys.argv[0]).parent / 'sequence.calls').open('a') as stream:
    stream.write(role + '\n')

if role.startswith('reviewer_'):
    if gate := os.environ.get('FACTORY_TEST_REVIEWER_GATE'):
        with socket.socket(socket.AF_UNIX) as peer:
            peer.connect(gate)
            assert peer.recv(2) == b'go'
    if role == 'reviewer_2' and os.environ.get('FACTORY_TEST_REVIEWER_FAULT') == 'prose':
        print('I looked, but have no JSON result.')
        sys.exit(0)
    mode = os.environ['FACTORY_TEST_REVIEWER_MODE']
    index = int(role[-1]) - 1
    reports = json.loads(os.environ['FACTORY_TEST_REPORTS']) or ['', '', '']
    report = reports[index] if mode == 'reports' or (mode == 'second' and index == 1) else ''
    print(json.dumps({'satisfied': not bool(report), 'findings': [report] if report else []}))
else:
    mode = os.environ['FACTORY_TEST_SYNTH_MODE']
    satisfied = mode == 'always' or (mode == 'first' and count > 1)
    print(json.dumps({'satisfied': satisfied, 'findings': [] if satisfied else ['Resolve the combined concern.']}))
