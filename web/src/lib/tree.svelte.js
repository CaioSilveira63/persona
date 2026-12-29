import { query } from './api.js';
import { parent } from './paths.js';
import { withLooks } from './projects.js';
import { failed } from './toast.svelte.js';

const KEY = 'persona.expanded';

function stored() {
  try {
    return JSON.parse(localStorage.getItem(KEY)) ?? [];
  } catch {
    return [];
  }
}

// Lists are replaced, never changed in place, so nothing inside them is tracked.
class Tree {
  nodes = $state.raw([]);
  projects = $state.raw([]);
  expanded = $state.raw(new Set(stored()));
  loaded = $state(false);
  paths = $derived(new Set(this.nodes.map((n) => n.path)));
  projectAt = $derived(new Map(this.projects.map((p) => [p.path, p])));
}

export const tree = new Tree();
let rev = 0;

/** Reads the tree again. When nothing changed the server says only that. */
export async function loadTree() {
  try {
    const news = await query('tree', { since: rev });
    if (!news) return;
    rev = news.rev;
    tree.nodes = news.nodes;
    tree.projects = withLooks(news.projects);
    tree.loaded = true;
  } catch (error) {
    failed(error);
  }
}

export function setExpanded(path, open) {
  if (tree.expanded.has(path) === open) return;
  const next = new Set(tree.expanded);
  if (open) next.add(path);
  else next.delete(path);
  tree.expanded = next;
  localStorage.setItem(KEY, JSON.stringify([...next]));
}

export const toggle = (path) => setExpanded(path, !tree.expanded.has(path));

/** Opens every folder above path, so it is visible in the sidebar. */
export function reveal(path) {
  for (let dir = parent(path); dir; dir = parent(dir)) setExpanded(dir, true);
}

export const exists = (path) => tree.paths.has(path);

export const project = (path) => tree.projectAt.get(path);

/** The look of the closest project holding path, or of a plain file. */
export function look(path) {
  for (let dir = path; dir; dir = parent(dir)) {
    const found = project(dir);
    if (found) return found.look;
  }
  return { background: 'var(--starlight)', color: 'var(--ink)' };
}
