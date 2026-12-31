// Every operation of the context menu on a folder or file.
import { closeUnder, renamed } from '../panes/work.svelte.js';
import { post, put, query } from './api.js';
import * as files from './files.js';
import { base, href, join, parent, withExtension } from './paths.js';
import { follow as followTab, openFile } from './router.svelte.js';
import { flushAll } from './saver.js';
import { copy, failed, toast } from './toast.svelte.js';
import { exists, loadTree, setExpanded, tree } from './tree.svelte.js';
import { ask } from './ui.svelte.js';

async function run(fn) {
  try {
    await flushAll();
    await fn();
    await loadTree();
  } catch (error) {
    failed(error);
  }
}

const cleanName = (name) => name.trim().replace(/\//g, '-');
const where = (dir) => (dir ? '/' + dir : 'the top level');

async function create(dir, title, fields, content) {
  const values = await ask({ title, description: 'In ' + where(dir), confirm: 'Create', fields });
  if (!values) return;
  const path = join(dir, withExtension(cleanName(values.name)));
  await run(async () => {
    await put('file', { path, content: content(values), version: 0 });
    if (dir) setExpanded(dir, true);
    openFile(path);
  });
}

export const newNote = (dir) =>
  create(dir, 'New note', [{ name: 'name', label: 'Name', placeholder: 'ideas.md' }], () => '');

export async function newFolder(dir) {
  const values = await ask({
    title: 'New folder',
    description: 'In ' + where(dir),
    confirm: 'Create',
    fields: [{ name: 'name', label: 'Name' }],
  });
  if (!values) return;
  const path = join(dir, cleanName(values.name));
  await run(async () => {
    await post('folder', { path });
    if (dir) setExpanded(dir, true);
    setExpanded(path, true);
  });
}

/** Stores files a person chose or dropped in a folder. Returns their paths. */
export async function addFiles(dir, list) {
  const added = [];
  if (!list.length) return added;
  toast(list.length > 1 ? `Adding ${list.length} files` : `Adding ${list[0].name}`);
  try {
    for (const file of list) added.push(await files.store(file, dir, (path) => exists(path) || added.includes(path)));
  } catch (error) {
    failed(error);
  }
  await loadTree();
  if (dir) setExpanded(dir, true);
  return added;
}

export async function chooseFiles(dir) {
  const added = await addFiles(dir, await files.choose({ multiple: true }));
  if (added.length === 1) openFile(added[0]);
}

export async function replaceFile(path, rev) {
  const [file] = await files.choose();
  if (!file) return;
  await run(async () => {
    await files.replace(path, file, rev);
    toast('Replaced');
  });
}

/** Follows open tabs and folders when they, or a folder above them, moved. */
function follow(from, to) {
  renamed(from, to);
  followTab();
  for (const path of [...tree.expanded]) {
    if (path === from || path.startsWith(from + '/')) setExpanded(to + path.slice(from.length), true);
  }
}

async function move(from, to) {
  if (to === from) return;
  await run(async () => {
    const reply = await post('move', { from, to });
    follow(from, to);
    toast(reply.output.includes('NOT updated') ? 'Moved, but some links were not updated' : 'Moved');
  });
}

export async function rename(node) {
  const values = await ask({
    title: 'Rename',
    confirm: 'Rename',
    fields: [{ name: 'name', label: 'Name', value: base(node.path) }],
  });
  if (!values) return;
  const name = cleanName(values.name);
  await move(node.path, join(parent(node.path), node.dir || !files.isNote(node.path) ? name : withExtension(name)));
}

export async function moveTo(node) {
  const folders = tree.nodes.filter((n) => n.dir && n.path !== node.path && !n.path.startsWith(node.path + '/'));
  const values = await ask({
    title: `Move ${base(node.path)}`,
    confirm: 'Move',
    fields: [
      {
        name: 'folder',
        label: 'To folder',
        value: parent(node.path),
        options: [{ value: '', text: '/ (top level)' }, ...folders.map((f) => ({ value: f.path, text: '/' + f.path }))],
      },
    ],
  });
  if (values) await move(node.path, join(values.folder, base(node.path)));
}

export async function duplicate(node) {
  await run(async () => {
    const file = await query('file', { path: node.path });
    const stem = node.path.replace(/\.md$/, '');
    let path = `${stem} copy.md`;
    for (let i = 2; exists(path); i++) path = `${stem} copy ${i}.md`;
    await put('file', { path, content: file.content, version: 0 });
    openFile(path);
  });
}

export async function download(node) {
  if (!files.isNote(node.path)) return files.download(files.source(node.path, { download: 1 }), base(node.path));
  await run(async () => {
    const file = await query('file', { path: node.path });
    saveBlob(new Blob([file.content], { type: 'text/markdown' }), base(node.path));
  });
}

export function saveBlob(blob, name) {
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}

export const copyLink = (node) =>
  copy(`${files.isImage(node.path) ? '!' : ''}[${node.dir ? base(node.path) : files.nameOf(node.path)}](${href(node.path)})`, 'Link copied');
export const copyPath = (node) => copy('/' + node.path, 'Path copied');

export async function remove(node) {
  const values = await ask({
    title: `Delete ${base(node.path)}?`,
    description: node.dir
      ? 'The folder and everything in it will be deleted. Files can be restored from History for 90 days.'
      : 'You can restore it from History for 90 days.',
    confirm: 'Delete',
    danger: true,
  });
  if (!values) return;
  await run(async () => {
    await post('delete', { path: node.path });
    closeUnder(node.path);
    followTab();
  });
}
