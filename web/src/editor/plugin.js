// Connects ProseMirror to the Svelte parts: changes, the "/" and "@" menus,
// checkboxes and links.
import { Plugin } from '@milkdown/prose/state';

const trigger = /(^|\s)([/@])([^\s/@]{0,40})$/;

/** The menu request at the cursor: "/heading" or "@note". */
export function suggestion(state) {
  const { $from, empty } = state.selection;
  if (!empty || !$from.parent.isTextblock || $from.parent.type.spec.code) return null;
  const before = $from.parent.textBetween(0, $from.parentOffset, undefined, '\ufffc');
  const m = trigger.exec(before);
  if (!m) return null;
  return { kind: m[2], text: m[3].toLowerCase(), from: $from.pos - m[3].length - 1, to: $from.pos };
}

export function personaPlugin({ onChange, onUpdate, onKey, onLink, onBlur }) {
  return new Plugin({
    props: {
      handleKeyDown: (_view, event) => onKey(event),
      handleDOMEvents: {
        blur: () => void onBlur(),
        // The checkbox of a task item is drawn in its left margin.
        mousedown(view, event) {
          const li = event.target.closest?.('li[data-item-type="task"]');
          if (!li || event.clientX > li.getBoundingClientRect().left) return false;
          const pos = view.posAtDOM(li, 0) - 1;
          const node = view.state.doc.nodeAt(pos);
          if (!node) return false;
          event.preventDefault();
          view.dispatch(view.state.tr.setNodeMarkup(pos, undefined, { ...node.attrs, checked: !node.attrs.checked }));
          return true;
        },
        click(_view, event) {
          const link = event.target.closest?.('a[href]');
          if (!link) return false;
          event.preventDefault();
          onLink(link.getAttribute('href'), event);
          return true;
        },
      },
    },
    view: () => ({
      update(view, previous) {
        if (!view.state.doc.eq(previous.doc)) onChange();
        onUpdate(view);
      },
    }),
  });
}
