"""POSIX CLI integration checks; run with npm run test:pty (Python 3)."""

import contextlib
import fcntl
import os
from pathlib import Path
import pty
import select
import signal
import struct
import subprocess
import termios
import time
import unittest


ROOT = Path(__file__).resolve().parents[1]
ENTER = b"\x1b[?1049h\x1b[?25l"
LEAVE = b"\x1b[0m\x1b[?25h\x1b[?1049l"
REDRAW = b"\x1b[H\x1b[J"
CONTROLS_END = b"Q Quit"


class CliTest(unittest.TestCase):
    @contextlib.contextmanager
    def launch(self, command):
        master, slave = pty.openpty()
        try:
            fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 24, 80, 0, 0))
            # Keep the slave open so we can compare its settings after exit.
            original = termios.tcgetattr(slave)
            self.assertTrue(original[3] & termios.ICANON)
            with subprocess.Popen(command, cwd=ROOT, stdin=slave, stdout=slave,
                                  stderr=slave, start_new_session=True) as cli:
                try:
                    output = self.read_until(master, CONTROLS_END)
                    self.assertIn(ENTER, output)
                    self.assertFalse(termios.tcgetattr(slave)[3] & termios.ICANON)
                    first_frame = output.split(REDRAW, 1)[1].split(CONTROLS_END, 1)[0]
                    # The PTY may translate LF to CRLF; CR alone does not advance a row.
                    self.assertEqual(first_frame.count(b'\n'), 23)
                    # Gravity does not score: this redraw proves readline decoded ↓.
                    os.write(master, b"\x1b[B")
                    self.read_until(master, REDRAW + b"Score: 1")
                    yield cli, master
                    self.assertEqual(termios.tcgetattr(slave), original)
                finally:
                    if cli.poll() is None:
                        os.killpg(cli.pid, signal.SIGKILL)
        finally:
            os.close(slave)
            os.close(master)

    def read_until(self, master, marker):
        output = bytearray()
        deadline = time.monotonic() + 5
        while marker not in output:
            remaining = deadline - time.monotonic()
            if remaining <= 0 or not select.select([master], [], [], remaining)[0]:
                self.fail(f"Timed out waiting for {marker!r}; tail: {output[-2000:]!r}")
            output.extend(os.read(master, 4096))
        return bytes(output)

    def test_npm_start_and_keyboard_quit(self):
        with self.launch(['npm', 'start']) as (cli, master):
            os.write(master, b'q')
            self.read_until(master, LEAVE)
            self.assertEqual(cli.wait(timeout=5), 0)

    def test_process_signals(self):
        # Send signals to Node directly, not the npm launcher.
        for sig in (signal.SIGHUP, signal.SIGINT, signal.SIGTERM):
            with self.subTest(signal=sig.name):
                with self.launch(['node', 'terminal.js']) as (cli, master):
                    cli.send_signal(sig)
                    self.read_until(master, LEAVE)
                    self.assertEqual(cli.wait(timeout=5), 128 + sig.value)


if __name__ == '__main__':
    unittest.main()
