// Pure helpers for tree paths, which have no leading slash.
export const base = (path) => path.slice(path.lastIndexOf('/') + 1);
export const parent = (path) => path.slice(0, Math.max(path.lastIndexOf('/'), 0));
export const join = (dir, name) => (dir ? dir + '/' + name : name);

const escapeSegment = (s) => encodeURIComponent(s).replace(/\(/g, '%28').replace(/\)/g, '%29');

/** A path as the destination of a markdown link or a URL: /a/my%20note.md */
export const href = (path) => '/' + path.split('/').map(escapeSegment).join('/');

/** The tree path an internal link points to, or null for anything else. */
export function fromHref(link) {
  if (!link || !link.startsWith('/') || link.startsWith('//')) return null;
  try {
    return decodeURIComponent(link.slice(1).split('#')[0]);
  } catch {
    return null;
  }
}

export const withExtension = (name) => (name.endsWith('.md') ? name : name + '.md');

const { compare } = new Intl.Collator();
const rank = (n) => (!n.dir && base(n.path) === 'index.md' ? 0 : n.dir ? 1 : 2);

/** Nests the flat node list the server sends. */
export function buildTree(nodes) {
  const root = { path: '', dir: true, children: [] };
  const byPath = new Map([['', root]]);
  for (const node of nodes) byPath.set(node.path, { ...node, children: [] });
  for (const node of nodes) byPath.get(parent(node.path))?.children.push(byPath.get(node.path));
  for (const node of byPath.values()) {
    node.children.sort((a, b) => rank(a) - rank(b) || compare(base(a.path), base(b.path)));
  }
  return root;
}

/** Keeps the entries whose name contains text, and the folders leading to them. */
export function filterTree(node, text) {
  const children = node.children.map((c) => filterTree(c, text)).filter(Boolean);
  if (children.length || base(node.path).toLowerCase().includes(text)) return { ...node, children };
  return null;
}
