// Stored files inside a note: how images are drawn, and what is inserted.
import { isImage, nameOf, source } from '../lib/files.js';
import { fromHref, href } from '../lib/paths.js';

/** Draws an image of the tree from the server; its markdown keeps the path. */
export function imageView(node) {
  const dom = document.createElement('img');
  const path = fromHref(node.attrs.src);
  dom.src = path === null ? node.attrs.src : source(path);
  dom.alt = node.attrs.alt || '';
  if (node.attrs.title) dom.title = node.attrs.title;
  return { dom };
}

/** What a file looks like in a note: the image itself, or a link. */
export function reference(schema, path) {
  const name = nameOf(path);
  if (isImage(path)) return schema.nodes.image.create({ src: href(path), alt: name });
  return schema.text(name, [schema.marks.link.create({ href: href(path) })]);
}

/** Puts files at a position, or under the block there when it takes only text. */
export function insert(view, paths, at) {
  const { tr, schema, doc, selection } = view.state;
  const pos = Math.min(at ?? selection.from, doc.content.size);
  const nodes = paths.flatMap((path, i) => (i ? [schema.text(' '), reference(schema, path)] : [reference(schema, path)]));
  const $pos = doc.resolve(pos);
  if ($pos.parent.inlineContent && !$pos.parent.type.spec.code) tr.insert(pos, nodes);
  else tr.insert($pos.depth ? $pos.after(1) : pos, schema.nodes.paragraph.create(null, nodes));
  view.dispatch(tr.setStoredMarks([]).scrollIntoView());
  view.focus();
}
