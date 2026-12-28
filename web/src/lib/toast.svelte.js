export const toasts = $state({ list: [] });
let next = 0;

export function toast(title, kind = 'success') {
  const id = ++next;
  toasts.list.push({ id, title, kind });
  setTimeout(() => dismiss(id), kind === 'error' ? 8000 : 3000);
}

export const failed = (error) => toast(error.message, 'error');
export const dismiss = (id) => (toasts.list = toasts.list.filter((t) => t.id !== id));

export async function copy(text, what = 'Copied') {
  try {
    await navigator.clipboard.writeText(text);
    toast(what);
  } catch {
    toast('Your browser did not allow copying', 'error');
  }
}
