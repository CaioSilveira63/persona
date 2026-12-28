import { fromHref } from './paths.js';

/** Which screen a pathname is, and the file or project folder it shows. */
export function screen(pathname) {
  if (pathname.startsWith('/f/')) return { name: 'file', path: fromHref(pathname.slice(2)) };
  if (pathname.startsWith('/p/')) return { name: 'project', path: fromHref(pathname.slice(2)) };
  if (pathname.startsWith('/reveal/')) return { name: 'vault', entry: pathname.slice('/reveal/'.length) };
  return { name: { '/projects': 'projects', '/vault': 'vault', '/settings': 'settings' }[pathname] ?? 'home' };
}

/** The same for two addresses of one thing, so it is never open twice. */
export function screenKey(pathname) {
  const { name, path = '' } = screen(pathname);
  return name + ':' + path;
}
