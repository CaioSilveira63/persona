const units = [['year', 31536000], ['month', 2592000], ['day', 86400], ['hour', 3600], ['minute', 60]];
const relative = new Intl.RelativeTimeFormat('en', { numeric: 'auto' });

export function ago(value) {
  if (!value || value.startsWith('0001')) return 'never';
  const seconds = (new Date(value) - Date.now()) / 1000;
  for (const [unit, size] of units) {
    if (Math.abs(seconds) >= size) return relative.format(Math.round(seconds / size), unit);
  }
  return 'just now';
}

export const dateTime = (value) => new Date(value).toLocaleString('en', { dateStyle: 'medium', timeStyle: 'short' });
