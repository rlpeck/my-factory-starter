import os, pty, subprocess, select, time, termios, fcntl, struct

# Exercise npm start against an actual 24-row terminal, not piped stdin.
def run(quit_key):
    master, slave = pty.openpty()
    fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack('HHHH', 24, 80, 0, 0))
    before = termios.tcgetattr(slave)
    proc = subprocess.Popen(['npm', 'start'], stdin=slave, stdout=slave, stderr=slave)
    def read_until(needle):
        data = b''
        deadline = time.monotonic() + 4
        while needle not in data and time.monotonic() < deadline:
            if select.select([master], [], [], .05)[0]:
                data += os.read(master, 65536)
        assert needle in data, (needle, data)
        return data
    def key(value):
        os.write(master, value)
        return read_until(b'\xe2\x95\x9d')  # bottom-right border: complete redraw
    try:
        initial = read_until(b'\x1b[?25l')
        assert b'T E T R I S' in initial
        assert key(b'\x1b[D') != key(b'\x1b[C')
        key(b'\x1b[A')
        key(b'\x1b[B')
        key(b' ')
        assert b'PAUSED' in key(b'p')
        os.write(master, b'\x1b[B')
        assert not select.select([master], [], [], .15)[0], 'paused input redrew board'
        assert b'PAUSED' not in key(b'p')
        assert b'Score: 0' in key(b'r')
        os.write(master, quit_key)
        read_until(b'\x1b[?25h')
        assert proc.wait(timeout=4) == 0
        assert termios.tcgetattr(slave) == before, 'terminal settings not restored'
        print('PASS npm start: arrows, space, pause/resume, restart, quit', repr(quit_key))
    finally:
        if proc.poll() is None:
            proc.kill()
            proc.wait()
        os.close(master)
        os.close(slave)

for quit_key in (b'q', b'\x1b', b'\x03'):
    run(quit_key)
