export const FALL_INTERVAL_MS = 1000;

export function getLevel({ lines = 0 } = {}) {
  return Math.floor(lines / 10) + 1;
}

export function getFallInterval(state) {
  return Math.max(100, FALL_INTERVAL_MS - (getLevel(state) - 1) * 100);
}
