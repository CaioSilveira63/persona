import { toggleMark } from '@milkdown/prose/commands';
import { fromHref, href } from '../lib/paths.js';
import { ask } from '../lib/ui.svelte.js';

async function link(view) {
  const type = view.state.schema.marks.link;
  const { from, to } = view.state.selection;
  if (view.state.doc.rangeHasMark(from, to, type)) return view.dispatch(view.state.tr.removeMark(from, to, type));
  const values = await ask({ title: 'Add link', confirm: 'Add', fields: [{ name: 'url', label: 'Address or /path/to/note.md' }] });
  if (!values) return;
  let target = values.url.trim();
  const internal = fromHref(target);
  if (internal !== null) target = href(internal);
  else if (!/^[a-z][a-z0-9+.-]*:/i.test(target)) target = 'https://' + target;
  view.dispatch(view.state.tr.addMark(from, to, type.create({ href: target })));
  view.focus();
}

export function applyMark(view, name) {
  if (name === 'link') return link(view);
  const type = view.state.schema.marks[name];
  if (type) toggleMark(type)(view.state, view.dispatch);
  view.focus();
}
