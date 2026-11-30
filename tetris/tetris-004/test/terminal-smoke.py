"""Run with python3 test/terminal-smoke.py on a POSIX host."""

import fcntl
import os
from pathlib import Path
import pty
import re
import select
import signal
import struct
import subprocess
import termios
import time

ROWS, COLUMNS = 24, 80
ENTER = b'\x1b[?1049h\x1b[?25l\x1b[2J'
LEAVE = b'\x1b[0m\x1b[?25h\x1b[?1049l'
HOME, ERASE = b'\x1b[H', b'\x1b[K'
STYLE = re.compile(rb'\x1b\[\d+m')
# Expect a home command, exactly 23 line breaks and no final newline.
# The PTY may insert an additional CR via its ONLCR output processing.
ROW_BREAK = re.compile(re.escape(ERASE) + rb'\r{1,2}\n')
FRAME = re.compile(re.escape(HOME) + (rb'[^\r\n]*?' + ROW_BREAK.pattern)
                   * (ROWS - 1) + rb'[^\r\n]*?' + re.escape(ERASE))


class Output:
    def __init__(self, fd):
        self.fd = fd
        self.pending = b''

    def read_until(self, match):
        deadline = time.monotonic() + 5
        while (end := match(self.pending)) is None:
            remaining = deadline - time.monotonic()
            if remaining <= 0 or not select.select([self.fd], [], [], remaining)[0]:
                raise AssertionError(f'Timed out waiting for terminal output: {self.pending[:300]!r}')
            self.pending += os.read(self.fd, 4096)
        data, self.pending = self.pending[:end], self.pending[end:]
        return data

    def enter(self):
        # npm prints its banner before the game enters the alternate screen.
        self.read_until(lambda data: (index + len(ENTER)) if (index := data.find(ENTER)) >= 0 else None)

    def next_update(self):
        def match(data):
            if data.startswith(LEAVE):
                return len(LEAVE)
            frame = FRAME.match(data)
            return frame.end() if frame else None

        data = self.read_until(match)
        if data == LEAVE:
            return None
        rows = [STYLE.sub(b'', row).decode('utf-8')
                for row in ROW_BREAK.split(data[len(HOME):-len(ERASE)])]
        assert len(rows) == ROWS
        # These glyphs are single-column in an 80-column UTF-8 terminal. With
        # no other controls or wrapping, the bottom-row write cannot scroll.
        assert all(row.isprintable() and len(row) < COLUMNS for row in rows), rows
        assert rows[0].startswith('╭') and rows[21].startswith('╰'), rows
        assert rows[22].startswith('Score: ') and rows[23].endswith('Q Quit'), rows
        return rows


def piece_column(rows):
    return min(row.index('█') for row in rows[1:21] if '█' in row)


def main():
    master, slave = pty.openpty()
    child = None
    try:
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack('HHHH', ROWS, COLUMNS, 0, 0))
        original_mode = termios.tcgetattr(slave)
        child = subprocess.Popen(
            ['npm', 'start'], cwd=Path(__file__).resolve().parents[1],
            stdin=slave, stdout=slave, stderr=slave, start_new_session=True,
            env={**os.environ, 'TERM': 'xterm-256color'},
        )
        output = Output(master)
        output.enter()
        initial = output.next_update()
        assert initial is not None
        column = piece_column(initial)
        os.write(master, b'\x1b[D')  # Left arrow through readline, not a controller fake.
        for _ in range(4):  # Allow a gravity redraw already in flight.
            moved = output.next_update()
            assert moved is not None
            if piece_column(moved) == column - 2:
                break
        else:
            raise AssertionError('Left arrow did not move the piece one cell left')

        os.write(master, b'q')
        for _ in range(4):
            if output.next_update() is None:
                break
        else:
            raise AssertionError('Quit did not restore the cursor and alternate screen')
        assert child.wait(timeout=5) == 0
        assert termios.tcgetattr(slave) == original_mode, 'terminal input mode was not restored'
    finally:
        if child is not None and child.poll() is None:
            os.killpg(child.pid, signal.SIGKILL)
            child.wait()
        os.close(master)
        os.close(slave)
    print('24-row npm start smoke check passed')


if __name__ == '__main__':
    main()
