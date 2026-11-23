const cyan = '\x1b[96m';
const yellow = '\x1b[93m';
const dim = '\x1b[2m';
const reset = '\x1b[0m';

export function renderBoard() {
  const sidebar = [
    `${yellow}Score: 0${reset}`,
    'Lines: 0',
    '',
    'Controls',
    'Q / Esc: quit',
    'Ctrl+C: quit',
  ];
  const rows = Array.from({ length: 20 }, (_, row) =>
    `${cyan}║${reset}${dim}${'··'.repeat(10)}${reset}${cyan}║${reset}` +
    (sidebar[row] ? `  ${sidebar[row]}` : '')
  );

  return [
    `${cyan}     T E T R I S${reset}`,
    `${cyan}╔${'═'.repeat(20)}╗${reset}`,
    ...rows,
    `${cyan}╚${'═'.repeat(20)}╝${reset}`,
  ].join('\n');
}
