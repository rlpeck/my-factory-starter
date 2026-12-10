#!/usr/bin/env python3
"""ACP test agent. Product behavior lives in the existing external doubles."""
import json
import os
from pathlib import Path
import socket
import subprocess
import sys

home = Path(__file__).parent
config = Path(os.environ['PI_CODING_AGENT_DIR'])
role = config.name
session = 'fixture-session'
initialized = False
created = False

def send(message):
    print(json.dumps(dict(jsonrpc='2.0', **message)), flush=True)

def chunk(text):
    send(dict(method='session/update', params=dict(sessionId=session, update=dict(
        sessionUpdate='agent_message_chunk', content=dict(type='text', text=text)))))

for line in sys.stdin:
    request = json.loads(line)
    method = request['method']
    params = request.get('params', {})
    if method == 'initialize':
        assert params['protocolVersion'] == 1
        initialized = True
        send(dict(id=request['id'], result=dict(protocolVersion=1, agentCapabilities={}, authMethods=[])))
    elif method == 'session/new':
        assert initialized and Path(params['cwd']) == Path.cwd()
        assert params['mcpServers'] == []
        created = True
        send(dict(id=request['id'], result=dict(sessionId=session)))
    elif method == 'session/prompt':
        assert created and params['sessionId'] == session
        prompt = '\n'.join(block['text'] for block in params['prompt'] if block['type'] == 'text')
        text = json.loads(os.environ.get('FACTORY_TEST_SAYS', '[]')) if role == 'doer' else []
        held = role in json.loads(os.environ.get('FACTORY_TEST_HOLD', '[]'))
        if text:
            first = text[0] + '\n'
            pieces = os.environ.get('FACTORY_TEST_PIECES') == 'true'
            for part in (list(first) if pieces else [first]):
                chunk(part)
        if held:
            if role == 'doer':
                (Path.cwd() / 'pending-attempt.txt').write_text('Unfinished attempt\n')
            if not text:
                chunk('started\n')
            with socket.socket(socket.AF_UNIX) as peer:
                peer.connect(os.environ['FACTORY_TEST_CONTROL'])
                peer.sendall((json.dumps(dict(role=role))+'\n').encode())
                assert peer.recv(1) == b'g'
        for rest in text[1:]:
            chunk(rest+'\n')
        env = dict(os.environ, FACTORY_TEST_ACP_HARNESS=sys.argv[0])
        if role in ('planner', 'doer', 'validator'):
            command = ['bash', str(home/'agent.sh'), '--print', '--no-session', *sys.argv[1:], prompt]
        else:
            command = [sys.executable, str(home/'fan-agent.py'), *sys.argv[1:], prompt]
        if role == 'doer':
            (Path.cwd()/'pending-attempt.txt').unlink(missing_ok=True)
        process = subprocess.Popen(command, stdout=subprocess.PIPE, text=True, env=env)
        for output in process.stdout:
            chunk(output)
        code = process.wait()
        if code:
            send(dict(id=request['id'], error=dict(code=-32603, message=f'{role} failed: exit {code}')))
        else:
            send(dict(id=request['id'], result=dict(stopReason='end_turn', usage=dict(inputTokens=100, outputTokens=20))))
    elif 'id' in request:
        send(dict(id=request['id'], error=dict(code=-32601, message='unsupported fixture method')))
