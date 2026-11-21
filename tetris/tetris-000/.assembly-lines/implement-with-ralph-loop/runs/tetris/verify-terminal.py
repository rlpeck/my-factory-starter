"""Run from the product root: python3 <path-to-this-file>."""
import fcntl
import os
import pty
import re
import select
import struct
import subprocess
import termios
import time

master, slave = pty.openpty()
fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack('HHHH', 24, 80, 0, 0))
before = termios.tcgetattr(slave)
process = subprocess.Popen(['npm', 'start'], stdin=slave, stdout=slave, stderr=slave)
transcript = bytearray()

def receive(seconds=0.2):
    result = bytearray()
    deadline = time.monotonic() + seconds
    while time.monotonic() < deadline:
        if select.select([master], [], [], max(0, deadline - time.monotonic()))[0]:
            result.extend(os.read(master, 65536))
    transcript.extend(result)
    return bytes(result)

def send(keys, seconds=0.2):
    os.write(master, keys)
    return receive(seconds)

try:
    startup = receive(1.5)
    assert b'\x1b[?1049h' in startup, 'interactive mode did not start'
    assert b'TETRIS' in startup
    assert b'PAUSED' in send(b'p')
    assert receive(1.1) == b'', 'gravity redraws while paused'
    assert b'TETRIS' in send(b'p')
    assert b'TETRIS' in send(b'\x1b[D\x1b[A\x1b[C\x1b[B')
    assert b'TETRIS' in receive(1.1), 'gravity did not redraw'
    for _ in range(30):
        if b'GAME OVER' in send(b' ', 0.04):
            break
    else:
        raise AssertionError('hard drops did not reach game over')
    restarted = send(b'r')
    assert b'TETRIS | Score: 0 | Level: 1' in restarted
    assert b'GAME OVER' not in restarted
    send(b'q')
    assert process.wait(timeout=5) == 0
    receive()
    assert b'\x1b[?25h\x1b[?1049l' in transcript, 'missing screen/cursor cleanup'
    assert termios.tcgetattr(slave) == before, 'terminal mode not restored'
    # Each home-positioned frame contains the complete screen, no trailing newline.
    frames = re.split(rb'\x1b\[H(?:\x1b\[J)?', transcript)[1:]
    for frame in frames:
        frame = frame.split(b'\x1b[?25h')[0]
        rows = frame.replace(b'\r', b'').decode().split('\n')
        assert len(rows) == 24, len(rows)
        assert max(map(len, rows)) <= 80
    print(f'PASS: npm start in 80x24 PTY; {len(frames)} frames each <=24 rows/80 columns;')
    print('movement/rotation/drop, gravity, pause/resume, game over, restart, quit and terminal restoration verified.')
finally:
    if process.poll() is None:
        process.terminate()
        process.wait(timeout=5)
    os.close(master)
    os.close(slave)
