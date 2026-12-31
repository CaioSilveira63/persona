// Files other than notes: what they are, their address, and sending them.
import { get, post, put, request } from './api.js';
import { base, join } from './paths.js';

export const isNote = (path) => path.endsWith('.md');
export const isImage = (path) => /\.(png|jpe?g|webp|gif)$/i.test(path);

/** Where the browser loads a stored file from. */
export const source = (path, extra = {}) => '/api/web/stored?' + new URLSearchParams({ path, ...extra });

export const size = (bytes) => {
  const units = ['bytes', 'KB', 'MB', 'GB', 'TB'];
  let at = 0;
  for (; bytes >= 1024 && at < units.length - 1; at++) bytes /= 1024;
  return `${at > 1 && bytes < 10 ? bytes.toFixed(1).replace(/\.0$/, '') : Math.round(bytes)} ${units[at]}`;
};

/** Sends a file in pieces and returns the id that names it from then on. */
export async function send(file, onprogress = () => {}) {
  const { id, piece } = await post('upload', { size: file.size });
  const headers = { 'X-Persona-Upload': id };
  for (let at = 0; at < file.size; at += piece) {
    const part = new Blob([file.slice(at, at + piece)]);
    for (let tries = 1; ; tries++) {
      try {
        await request('PUT', 'upload?at=' + at, part, { headers });
        break;
      } catch (error) {
        // The server's own refusals are final; a lost connection is not.
        if (tries === 3 || (error.status >= 400 && error.status < 500)) throw error;
        await new Promise((resolve) => setTimeout(resolve, 1000 * tries));
      }
    }
    onprogress(Math.min(1, (at + piece) / file.size));
  }
  return id;
}

const LONGEST = 2560;
const LARGE = 2 << 20;

/** A large photo made smaller, which also drops the place it was taken. */
async function shrink(file) {
  const photo = /^image\/(jpeg|webp|hei[cf])$/.test(file.type) || /\.hei[cf]$/i.test(file.name);
  const foreign = /\.hei[cf]$/i.test(file.name);
  if (!photo || (file.size < LARGE && !foreign)) return file;
  try {
    const picture = await createImageBitmap(file);
    const scale = Math.min(1, LONGEST / Math.max(picture.width, picture.height));
    const canvas = document.createElement('canvas');
    canvas.width = Math.round(picture.width * scale);
    canvas.height = Math.round(picture.height * scale);
    canvas.getContext('2d').drawImage(picture, 0, 0, canvas.width, canvas.height);
    const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.88));
    if (!blob) return file;
    return new File([blob], file.name.replace(/\.[^.]*$/, '') + '.jpg', { type: 'image/jpeg' });
  } catch {
    return file; // a kind this browser cannot read goes as it is
  }
}

/** A name free in dir: photo.jpg, photo 2.jpg, … */
export function freePath(dir, name, taken) {
  // A stored file cannot look like a note.
  const clean = name.trim().replace(/[/\\]/g, '-').replace(/\.md$/i, '.txt') || 'file';
  const dot = clean.lastIndexOf('.') > 0 ? clean.lastIndexOf('.') : clean.length;
  let path = join(dir, clean);
  for (let i = 2; taken(path); i++) path = join(dir, `${clean.slice(0, dot)} ${i}${clean.slice(dot)}`);
  return path;
}

/** Stores a new file in dir and returns its path. */
export async function store(file, dir, taken) {
  const ready = await shrink(file);
  const path = freePath(dir, ready.name, taken);
  await put('stored', { path, upload: await send(ready), version: 0 });
  return path;
}

/** Puts other content in a stored file, whose version is rev. */
export async function replace(path, file, rev) {
  await put('stored', { path, upload: await send(file), version: rev });
}

export function choose({ multiple = false } = {}) {
  return new Promise((resolve) => {
    const input = document.createElement('input');
    input.type = 'file';
    input.multiple = multiple;
    input.onchange = () => resolve([...input.files]);
    input.oncancel = () => resolve([]);
    input.click();
  });
}

/** Lets the browser download an address by itself, whatever its size. */
export function download(url, name = '') {
  const a = document.createElement('a');
  a.href = url;
  a.download = name;
  a.click();
}

export const hasFiles = (event) => event.dataTransfer?.types.includes('Files') ?? false;
export const details = (path) => get('file?' + new URLSearchParams({ path }));
export const nameOf = (path) => base(path).replace(/\.[^.]+$/, '');
