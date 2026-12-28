// Pure helpers for the projects the server sends.
const ink = 'var(--ink)';
const looks = [
  { background: 'var(--lilac)', color: ink },
  { background: 'var(--starlight)', color: ink },
  { background: 'var(--blue)', color: 'var(--starlight)' },
  { background: 'var(--sky)', color: ink },
  { background: '#9382db', color: ink },
];

function hash(text) {
  let value = 0;
  for (const c of text) value = (value * 31 + c.codePointAt(0)) >>> 0;
  return value;
}

/** Gives each project a color: the one its path asks for, unless others have it already. */
export function withLooks(projects) {
  const used = looks.map(() => 0);
  const chosen = new Map();
  for (const path of projects.map((p) => p.path).sort()) {
    const least = Math.min(...used);
    let i = hash(path) % looks.length;
    while (used[i] > least) i = (i + 1) % looks.length;
    used[i]++;
    chosen.set(path, looks[i]);
  }
  return projects.map((p) => ({ ...p, look: chosen.get(p.path) }));
}

const rank = { high: 0, normal: 1, low: 2 };

/** The backlog in the order the terminal shows it: high priority first, then oldest. */
export const openTasks = (project) =>
  (project.tasks ?? [])
    .filter((t) => t.status === 'open')
    .sort((a, b) => rank[a.priority] - rank[b.priority] || a.created.localeCompare(b.created));

/** The day of a stamp such as 2026-12-23T14:30:00, which is already in the user's time zone. */
export function day(stamp, now = new Date()) {
  const [year, month, date] = stamp.slice(0, 10).split('-').map(Number);
  const options = { month: 'short', day: 'numeric', ...(year !== now.getFullYear() && { year: 'numeric' }) };
  return new Date(year, month - 1, date).toLocaleDateString('en', options);
}

export const isWebAddress = (value) => /^https?:\/\//i.test(value ?? '');
export const shortAddress = (value) => value.replace(/^https?:\/\//i, '').replace(/\/$/, '');
