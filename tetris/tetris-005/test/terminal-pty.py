#!/usr/bin/env python3
"""Exercise npm start over a real POSIX pseudo-terminal, without game hooks."""

import fcntl
import os
from pathlib import Path
import re
import select
import signal
import struct
import subprocess
import termios
import time

HEIGHT, WIDTH = 24, 45  # Exercise the narrowest supported layout.
ROOT = Path(__file__).resolve().parents[1]
ENTER = b'\x1b[?1049h\x1b[?25l'
LEAVE = b'\x1b[0m\x1b[?1049l\x1b[?25h'
HOME, END = b'\x1b[H', b'\x1b[J'
CELL = re.compile(r'  |\x1b\[(?:33|9[1-6])m██\x1b\[0m')


class Terminal:
    def __init__(self, master):
        self.master = master
        self.pending = b''

    def read_through(self, marker):
        deadline = time.monotonic() + 5
        while marker not in self.pending:
            remaining = deadline - time.monotonic()
            if remaining <= 0 or not select.select([self.master], [], [], remaining)[0]:
                raise AssertionError(f'Timed out waiting for {marker!r}; got {self.pending[-500:]!r}')
            self.pending += os.read(self.master, 65536)
        before, self.pending = self.pending.split(marker, 1)
        return before

    def send(self, keys):
        os.write(self.master, keys)

    def frame(self):
        assert self.read_through(HOME) == b'', 'Unexpected output before frame'
        return parse_frame(self.read_through(END))


def parse_frame(raw):
    # POSIX ONLCR may add a second carriage return, but no extra line feed.
    rows = re.split(r'\x1b\[K\r{1,2}\n', raw.decode('utf-8'))
    assert len(rows) == HEIGHT, f'Expected {HEIGHT} rows, got {len(rows)}: {raw[:120]!r}'
    assert rows[0] == '┌' + '─' * 20 + '┐'
    assert rows[21] == '└' + '─' * 20 + '┘'
    blocks = set()
    for y, line in enumerate(rows[1:21]):
        assert line.startswith('│') and line.endswith('│')
        cells = CELL.findall(line[1:-1])
        assert len(cells) == 10 and ''.join(cells) == line[1:-1], repr(line)
        blocks.update((x, y) for x, cell in enumerate(cells) if cell != '  ')
    # The board regex above accounts for every byte of each row, with ten
    # two-column cells and two border columns. Status/controls have no escapes.
    status = re.fullmatch(r'Score: (\d+)(  Game over)?', rows[22])
    assert status, repr(rows[22])
    over = bool(status[2])
    assert rows[23] == ('R Restart  Q Quit' if over else '←/→ Move  ↑ Turn  ↓ Soft  Space Drop  Q Quit')
    assert max(22, len(rows[22]), len(rows[23])) < WIDTH, 'Frame reaches wrap margin'
    return blocks, int(status[1]), over


def normalized(blocks):
    left = min(x for x, _ in blocks)
    top = min(y for _, y in blocks)
    return {(x - left, y - top) for x, y in blocks}


def play(terminal):
    spawn, score, over = terminal.frame()
    assert len(spawn) == 4 and score == 0 and not over
    falling, score, over = terminal.frame()
    assert falling == {(x, y + 1) for x, y in spawn} and score == 0 and not over

    for key, dx in [(b'\x1b[D', -1), (b'\x1b[C', 1)]:
        terminal.send(key)
        while True:
            moved, score, over = terminal.frame()
            assert score == 0 and not over and normalized(moved) == normalized(falling)
            if min(x for x, _ in moved) != min(x for x, _ in falling):
                assert min(x for x, _ in moved) == min(x for x, _ in falling) + dx
                break
        falling = moved

    # O does not rotate. If it spawns first, lock it and rotate the next piece.
    if normalized(falling) == {(0, 0), (0, 1), (1, 0), (1, 1)}:
        terminal.send(b' ')
        while score == 0:
            falling, score, over = terminal.frame()
        assert not over and len(falling) == 8 and any(y == 19 for _, y in falling)
    else:
        assert len(falling) == 4

    active_shape = normalized({(x, y) for x, y in falling if y < 10})
    terminal.send(b'\x1b[A')
    while True:
        rotated, actual, over = terminal.frame()
        assert actual == score and not over
        shape = normalized({(x, y) for x, y in rotated if y < 10})
        if shape != active_shape:
            assert shape == normalized({(-y, x) for x, y in active_shape})
            break

    terminal.send(b'\x1b[B')
    while True:
        _, actual, over = terminal.frame()
        assert not over
        if actual != score:
            assert actual == score + 1
            break

    # Stack pieces in the center until a new piece cannot spawn. Batching the
    # keys keeps gravity from making the result depend on the shuffled bag.
    terminal.send(b' ' * 24)
    previous_count = len(rotated)
    saw_drop = False
    while True:
        blocks, score, over = terminal.frame()
        assert score >= actual
        if over:
            assert saw_drop and any(y <= 1 for _, y in blocks)
            break
        if len(blocks) > previous_count:
            assert len(blocks) == previous_count + 4 and any(y == 19 for _, y in blocks)
            if not saw_drop:
                assert score > actual and (score - actual) % 2 == 0
                saw_drop = True
            previous_count = len(blocks)
        actual = score

    terminal.send(b'r')
    blocks, score, over = terminal.frame()
    assert len(blocks) == 4 and max(y for _, y in blocks) <= 1 and score == 0 and not over
    terminal.send(b'q')
    # A gravity frame may already be in flight when Q arrives.
    extra = terminal.read_through(LEAVE)
    while extra:
        assert extra.startswith(HOME) and END in extra
        frame, extra = extra[len(HOME):].split(END, 1)
        parse_frame(frame)


def main():
    master, slave = os.openpty()
    try:
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack('HHHH', HEIGHT, WIDTH, 0, 0))
        modes = termios.tcgetattr(slave)
        process = subprocess.Popen(
            ['npm', 'start'], cwd=ROOT, stdin=slave, stdout=slave, stderr=slave,
            env={**os.environ, 'TERM': 'xterm-256color'}, start_new_session=True,
        )
        try:
            terminal = Terminal(master)
            terminal.read_through(ENTER)
            raw = termios.tcgetattr(slave)
            assert not raw[3] & (termios.ICANON | termios.ECHO), 'Game did not enable raw input'
            play(terminal)
            assert process.wait(timeout=5) == 0
            assert termios.tcgetattr(slave) == modes, 'Terminal settings not restored'
        finally:
            if process.poll() is None:
                try:
                    os.killpg(process.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
                process.wait(timeout=5)
    finally:
        os.close(master)
        os.close(slave)
    print(f'PASS: npm start, gameplay, game over, restart, and clean quit at {WIDTH}×{HEIGHT}')


if __name__ == '__main__':
    main()
