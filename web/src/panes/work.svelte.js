// The open tabs and the panes that hold them. One thing is open only once, so
// two editors never write the same file.
import { href } from '../lib/paths.js';
import { screen, screenKey } from '../lib/screen.js';

const KEY = 'persona.tabs';
const NARROWEST = 440; // px a pane needs to sit beside another
const query = matchMedia('(max-width: 43.75rem)');

// tabs: { id, url, pane, preview }. A preview gives its place to the next thing
// opened; editing it or a double click keeps it.
export const work = $state({
  panes: [{ id: 1, size: 1, active: null }],
  tabs: [],
  focus: 1,
  width: 0,
  phone: query.matches,
  dragging: null,
});

let next = 2;
query.addEventListener('change', () => (work.phone = query.matches));

try {
  const { panes, tabs, focus } = JSON.parse(localStorage.getItem(KEY));
  if (panes.length && panes.some((p) => p.id === focus)) {
    Object.assign(work, { panes, focus, tabs: tabs.filter((t) => panes.some((p) => p.id === t.pane)) });
    for (const pane of work.panes) if (!work.tabs.some((t) => t.id === pane.active)) pane.active = tabsOf(pane.id)[0]?.id ?? null;
    next = Math.max(...panes.map((p) => p.id), ...tabs.map((t) => t.id)) + 1;
  }
} catch {
  // nothing stored
}

export function store() {
  const { panes, tabs, focus } = work;
  localStorage.setItem(KEY, JSON.stringify({ panes, tabs, focus }));
}

export const forget = () => localStorage.removeItem(KEY);

export const paneOf = (id) => work.panes.find((p) => p.id === id);
const tabOf = (id) => work.tabs.find((t) => t.id === id);
export function tabsOf(pane) {
  return work.tabs.filter((t) => t.pane === pane);
}
export const activeTab = () => tabOf(paneOf(work.focus).active);

/** Side by side when there is room, one above the other when there is not. */
export const stacked = () => work.width < work.panes.length * NARROWEST;
export const canSplit = () => work.panes.length === 1 || work.width >= (work.panes.length + 1) * NARROWEST;

export function show(tab) {
  paneOf(tab.pane).active = tab.id;
  work.focus = tab.pane;
}

/** Adds an empty pane beside another and gives it the focus. */
export function split(beside = work.focus, before = false) {
  const pane = { id: next++, size: 1, active: null };
  const at = work.panes.findIndex((p) => p.id === beside);
  pane.size = work.panes[at].size /= 2;
  work.panes.splice(before ? at : at + 1, 0, pane);
  work.focus = pane.id;
  return pane.id;
}

function sidePane() {
  const at = work.panes.findIndex((p) => p.id === work.focus);
  if (work.panes.length > 1) return (work.panes[at + 1] ?? work.panes[at - 1]).id;
  return split();
}

export function open(url, { side = false } = {}) {
  side &&= !work.phone;
  const key = screenKey(url);
  const found = work.tabs.find((t) => screenKey(t.url) === key);
  if (found) {
    found.url = url;
    if (side && found.pane === work.focus && tabsOf(found.pane).length > 1) move(found.id, sidePane());
    return show(found);
  }
  const pane = side ? sidePane() : work.focus;
  const replaced = work.phone ? tabOf(paneOf(pane).active) : tabsOf(pane).find((t) => t.preview);
  if (replaced) {
    Object.assign(replaced, { url, preview: true });
    return show(replaced);
  }
  const tab = { id: next++, url, pane, preview: true };
  const at = work.tabs.findIndex((t) => t.id === paneOf(pane).active);
  work.tabs.splice(at < 0 ? work.tabs.length : at + 1, 0, tab);
  show(tab);
}

export function keep(id) {
  const tab = tabOf(id);
  if (tab?.preview) tab.preview = false;
}

// After a tab left a pane: its neighbor shows, or the empty pane goes away.
function leave(paneId, index) {
  const pane = paneOf(paneId);
  const rest = tabsOf(paneId);
  if (!rest.length) return closePane(paneId);
  if (!rest.some((t) => t.id === pane.active)) pane.active = (rest[index] ?? rest.at(-1)).id;
}

export function closePane(id) {
  const at = work.panes.findIndex((p) => p.id === id);
  if (work.panes.length === 1) return void (work.panes[0].active = null);
  const heir = work.panes[at - 1] ?? work.panes[at + 1];
  heir.size += work.panes[at].size;
  work.panes.splice(at, 1);
  if (work.focus === id) work.focus = heir.id;
}

export function close(id) {
  const { pane } = tabOf(id);
  const index = tabsOf(pane).findIndex((t) => t.id === id);
  work.tabs = work.tabs.filter((t) => t.id !== id);
  leave(pane, index);
}

/** Moves a tab to a pane, before another tab or to the end. */
export function move(id, pane, before = null) {
  if (before === id) return;
  const tab = tabOf(id);
  const from = tab.pane;
  const index = tabsOf(from).findIndex((t) => t.id === id);
  const others = work.tabs.filter((t) => t.id !== id);
  const at = before === null ? others.length : others.findIndex((t) => t.id === before);
  // One preview per pane.
  Object.assign(tab, { pane, preview: false });
  others.splice(at, 0, tab);
  work.tabs = others;
  show(tab);
  if (from !== pane) leave(from, index);
}

const inside = (path, dir) => path === dir || path?.startsWith(dir + '/');

/** Follows what is open when it, or a folder above it, moved. */
export function renamed(from, to) {
  for (const tab of work.tabs) {
    const { name, path } = screen(tab.url);
    if (inside(path, from)) tab.url = (name === 'project' ? '/p' : '/f') + href(to + path.slice(from.length));
  }
}

export function closeUnder(path) {
  closeWhere((open) => inside(open, path));
}

/** Closes the files and projects for which test is true. */
export function closeWhere(test) {
  for (const { id, url } of [...work.tabs]) {
    const { path } = screen(url);
    if (path && test(path)) close(id);
  }
}
