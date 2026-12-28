// The one dialog, context menu and history window of the app.
export const ui = $state({ dialog: null, menu: null, history: null });

/** Shows a form or confirmation; resolves to the values, or null if cancelled. */
export function ask(dialog) {
  return new Promise((resolve) => {
    ui.dialog = {
      fields: [],
      ...dialog,
      done(values) {
        ui.dialog = null;
        resolve(values);
      },
    };
  });
}

export function openMenu(node, x, y) {
  ui.menu = { node, x, y };
}

export const openHistory = (path) => (ui.history = { path });

/** Cancels whatever is open over the page. */
export function closeAll() {
  ui.dialog?.done(null);
  ui.menu = null;
  ui.history = null;
}
