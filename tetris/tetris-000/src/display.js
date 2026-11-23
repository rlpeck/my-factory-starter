const cyan = '\x1b[96m';
const yellow = '\x1b[93m';
const reset = '\x1b[0m';

export function renderWelcome() {
  return [
    `${cyan}╔══════════════════════════════╗${reset}`,
    `${cyan}║          T E T R I S         ║${reset}`,
    `${cyan}╚══════════════════════════════╝${reset}`,
    '',
    `${yellow}       🟨 🟪 🟦 🟩 🟥${reset}`,
    '      Welcome to terminal Tetris!',
    '',
    '   Press Q, Esc, or Ctrl+C to exit.',
  ].join('\n');
}
