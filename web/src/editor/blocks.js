// The blocks a person can add beside or move: whatever sits at the top of the
// note, and every item of a list.
import { liftListItem } from '@milkdown/prose/schema-list';
import { TextSelection } from '@milkdown/prose/state';

const isList = (node) => node.type.name === 'bullet_list' || node.type.name === 'ordered_list';
const isItem = (node) => node.type.name === 'list_item';

/** The block nearest to a height on the screen: { pos, node, rect }. */
export function blockAt(view, y, items = true) {
  let best = null;
  let distance = Infinity;
  function visit(parent, start) {
    parent.forEach((node, offset) => {
      const pos = start + offset;
      const rect = view.nodeDOM(pos)?.getBoundingClientRect?.();
      if (!rect) return;
      if (items && isList(node)) return visit(node, pos + 1);
      const away = Math.max(rect.top - y, y - rect.bottom, 0);
      // An inner item wins over the one around it.
      if (away < distance || (away === 0 && distance === 0)) [best, distance] = [{ pos, node, rect }, away];
      if (items && isItem(node)) node.forEach((child, at) => isList(child) && visit(child, pos + 1 + at + 1));
    });
  }
  visit(view.state.doc, 0);
  return best;
}

/** Where a dragged block would land at a height: { pos, y, rect }. */
export function dropAt(view, y, dragged) {
  const block = blockAt(view, y, isItem(dragged.node));
  if (!block) return null;
  const { rect, node, pos } = block;
  const after = y > (rect.top + rect.bottom) / 2;
  return { pos: after ? pos + node.nodeSize : pos, y: after ? rect.bottom + 5 : rect.top - 5, rect };
}

/** Moves the block at from to a position given by dropAt. Null when it would stay put. */
export function move(state, from, to) {
  let node = state.doc.nodeAt(from);
  if (!node || (to >= from && to <= from + node.nodeSize)) return null;
  const { tr } = state;
  let target = to;
  if (isItem(node)) {
    const $from = state.doc.resolve(from);
    let $to = state.doc.resolve(to);
    // Between other blocks an item joins the list it touches, or starts one.
    if (!isList($to.parent)) {
      if ($to.nodeBefore && isList($to.nodeBefore)) target = to - 1;
      else if ($to.nodeAfter && isList($to.nodeAfter)) target = to + 1;
      $to = state.doc.resolve(target);
    }
    if (isList($to.parent)) node = itemFor($to.parent, node);
    else node = $from.parent.type.create($from.parent.attrs, node);
  }
  tr.insert(target, node);
  const start = tr.mapping.map(from);
  const $start = tr.doc.resolve(start);
  const size = $start.nodeAfter.nodeSize;
  // A list goes away with its last item.
  const alone = isItem($start.nodeAfter) && $start.parent.childCount === 1;
  tr.delete(start - (alone ? 1 : 0), start + size + (alone ? 1 : 0));
  const landed = tr.mapping.slice(1).map(target, -1);
  return tr.setSelection(TextSelection.near(tr.doc.resolve(Math.min(landed + 1, tr.doc.content.size)))).scrollIntoView();
}

function itemFor(list, item) {
  const ordered = list.type.name === 'ordered_list';
  return item.type.create(
    { ...item.attrs, listType: ordered ? 'ordered' : 'bullet', label: ordered ? '1.' : '•' },
    item.content,
  );
}

/** An empty line under the block at pos, or the block itself when it is one. */
export function addBelow(state, pos) {
  const node = state.doc.nodeAt(pos);
  const { tr, schema } = state;
  if (node.type.name === 'paragraph' && !node.content.size) return tr.setSelection(TextSelection.create(tr.doc, pos + 1));
  const paragraph = schema.nodes.paragraph.create();
  const end = pos + node.nodeSize;
  const item = isItem(node);
  tr.insert(end, item ? node.type.create({ ...node.attrs, checked: node.attrs.checked == null ? null : false }, paragraph) : paragraph);
  return tr.setSelection(TextSelection.create(tr.doc, end + (item ? 2 : 1))).scrollIntoView();
}

/** The block the cursor is in. */
export function blockOf(state) {
  const { $from } = state.selection;
  for (let depth = $from.depth; depth > 0; depth--) if (isItem($from.node(depth))) return $from.before(depth);
  return $from.depth ? $from.before(1) : $from.pos;
}

/** Takes the cursor's line out of every list it is in. */
export function leaveLists(view) {
  const lift = liftListItem(view.state.schema.nodes.list_item);
  while (lift(view.state, view.dispatch));
}

/** The list item around the cursor: { pos, node, list }. */
export function itemAround(state) {
  const { $from } = state.selection;
  for (let depth = $from.depth; depth > 0; depth--)
    if (isItem($from.node(depth))) return { pos: $from.before(depth), node: $from.node(depth), list: $from.node(depth - 1).type.name };
  return null;
}
