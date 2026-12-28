import { get } from './api.js';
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

export const tree = $state({ nodes: [], projects: [], expanded: stored(), loaded: false });

export async function loadTree() {
  try {
    const [files, list] = await Promise.all([get('tree'), get('projects')]);
    tree.nodes = files.nodes;
    tree.projects = withLooks(list.projects);
    tree.loaded = true;
  } catch (error) {
    failed(error);
  }
}

export function setExpanded(path, open) {
  const rest = tree.expanded.filter((p) => p !== path);
  tree.expanded = open ? [...rest, path] : rest;
  localStorage.setItem(KEY, JSON.stringify(tree.expanded));
}

export const toggle = (path) => setExpanded(path, !tree.expanded.includes(path));

/** Opens every folder above path, so it is visible in the sidebar. */
export function reveal(path) {
  for (let dir = parent(path); dir; dir = parent(dir)) {
    if (!tree.expanded.includes(dir)) setExpanded(dir, true);
  }
}

export const exists = (path) => tree.nodes.some((n) => n.path === path);

export const project = (path) => tree.projects.find((p) => p.path === path);

/** The look of the closest project holding path, or of a plain file. */
export function look(path) {
  for (let dir = path; dir; dir = parent(dir)) {
    const found = project(dir);
    if (found) return found.look;
  }
  return { background: 'var(--starlight)', color: 'var(--ink)' };
}
