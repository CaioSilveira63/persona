// The address always names the active tab. On a phone, / is the sidebar.
import { activeTab, open, work } from '../panes/work.svelte.js';
import { href } from './paths.js';

export { screen } from './screen.js';

export const route = $state({ pathname: location.pathname });

function address(url, replace) {
  if (url !== location.pathname) history[replace ? 'replaceState' : 'pushState']({}, '', url);
  route.pathname = url;
}

export function go(url, { replace = false, side = false } = {}) {
  if (url !== '/') open(url, { side });
  address(url, replace);
}

/** Makes the address follow the active tab, after tabs were closed or moved. */
export function follow({ replace = true } = {}) {
  if (work.phone && route.pathname === '/') return;
  address(activeTab()?.url ?? '/', replace);
}

window.addEventListener('popstate', () => {
  if (location.pathname !== '/') open(location.pathname);
  route.pathname = location.pathname;
  if (!work.phone && location.pathname === '/') follow();
});

/** The first screen: the address, else the tabs of the last visit, else the projects. */
export function start() {
  if (route.pathname !== '/') open(route.pathname);
  else if (!work.phone) activeTab() ? follow() : go('/projects', { replace: true });
}

/** A click with Cmd or Ctrl opens to the side. */
export const toSide = (event) => ({ side: event.metaKey || event.ctrlKey });

export const openFile = (path, options) => go('/f' + href(path), options);
export const openProject = (path, options) => go('/p' + href(path), options);
