const { startSession } = require('./terminal');

const { stdin, stdout } = process;

if (!stdin.isTTY || !stdout.isTTY) {
  console.error('Tetris needs an interactive terminal. Run npm start in a terminal.');
  process.exitCode = 1;
} else {
  startSession({
    input: stdin,
    output: stdout,
    scheduler: { setInterval, clearInterval },
    signals: process,
    onQuit: code => { process.exitCode = code; },
  });
}
