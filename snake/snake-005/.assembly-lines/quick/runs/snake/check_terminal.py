"""Run from the target root: python3 .assembly-lines/quick/runs/snake/check_terminal.py"""
import errno
import os
import pty
import re
import select
import signal
import termios
import time
import unicodedata


ROWS, COLS = 24, 35
ESC = "\x1b"
ENTER = ESC + "[?1049h" + ESC + "[?25l" + ESC + "[2J"
LEAVE = ESC + "[0m" + ESC + "[?25h" + ESC + "[?1049l"
ROW = re.compile(r"\x1b\[(\d+);1H(.*?)\x1b\[K")
COLOR = re.compile(r"\x1b\[[\d;]*m")


def check():
    gate_read, gate_write = os.pipe()
    pid, terminal = pty.fork()
    if pid == 0:
        os.close(gate_write)
        os.read(gate_read, 1)
        os.close(gate_read)
        os.execvp("go", ["go", "run", "main.go"])
    os.close(gate_read)
    waited = False
    transcript = bytearray()

    def wait_for(token, timeout=6, start=0):
        deadline = time.monotonic() + timeout
        while transcript.find(token, start) < 0:
            remaining = deadline - time.monotonic()
            if remaining <= 0 or not select.select([terminal], [], [], remaining)[0]:
                raise AssertionError(f"missing terminal output: {token!r}")
            transcript.extend(os.read(terminal, 65536))

    try:
        termios.tcsetwinsize(terminal, (ROWS, COLS))
        original = termios.tcgetattr(terminal)
        os.write(gate_write, b"x")
        wait_for(b"Eat gems to grow\x1b[K", timeout=90)
        os.write(terminal, b"\x1b[A")
        wait_for(b"Game over!  R to play again\x1b[0m\x1b[K")
        start = len(transcript)
        os.write(terminal, b"r")
        wait_for(b"Eat gems to grow\x1b[K", start=start)
        os.write(terminal, b"q")
        wait_for(LEAVE.encode())
        deadline = time.monotonic() + 6
        while time.monotonic() < deadline:
            exited, status = os.waitpid(pid, os.WNOHANG)
            if exited:
                waited = True
                assert os.waitstatus_to_exitcode(status) == 0
                break
            time.sleep(0.02)
        assert waited, "game did not exit after Q"
        assert termios.tcgetattr(terminal) == original, "TTY settings not restored"
        text = transcript.decode()
        assert text.startswith(ENTER) and text.endswith(LEAVE)
        body = text[len(ENTER):-len(LEAVE)]
        offset = 0
        frames = []
        while offset < len(body):
            frame = []
            for expected_row in range(1, 24):
                match = ROW.match(body, offset)
                assert match and int(match[1]) == expected_row <= ROWS
                raw = match[2]
                plain = COLOR.sub("", raw)
                assert all(ch.isprintable() for ch in plain)
                columns = sum(2 if unicodedata.east_asian_width(ch) in "WF" else 1 for ch in plain)
                assert columns < COLS, (expected_row, columns)
                frame.append(plain)
                offset = match.end()
            frames.append(frame)
        assert "●" in frames[0][11] and "◆" in "".join(frames[0])
        assert any("●" in frame[10] for frame in frames), "up arrow did not move the head up"
        assert any("Game over!" in frame[-1] for frame in frames)
        assert "Score: 0" in frames[-1][0] and "Eat gems" in frames[-1][-1]
        print(f"Verified {len(frames)} complete 23-row frames in a 24×35 PTY, including collision and restart; TTY restored.")
    except OSError as error:
        if error.errno == errno.EIO:
            raise AssertionError(f"terminal closed early: {transcript[-2000:]!r}") from error
        raise
    finally:
        if not waited:
            try:
                os.killpg(pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            os.waitpid(pid, 0)
        os.close(gate_write)
        os.close(terminal)


if __name__ == "__main__":
    check()
