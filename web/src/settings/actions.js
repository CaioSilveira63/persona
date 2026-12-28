import { get, post } from '../lib/api.js';
import { saveBlob } from '../lib/actions.js';
import { flushAll } from '../lib/saver.js';
import { copy, failed, toast } from '../lib/toast.svelte.js';
import { forget } from '../panes/work.svelte.js';
import { ask } from '../lib/ui.svelte.js';

/** Creates a connection token and shows it once. */
export async function connectAgent() {
  const values = await ask({
    title: 'Create an access key',
    description: 'You get a key to paste into the app. It lasts 90 days.',
    confirm: 'Create key',
    fields: [
      { name: 'name', label: 'Name, shown on every change it makes', placeholder: 'ChatGPT' },
      { name: 'password', label: 'Your password', type: 'password', autocomplete: 'current-password' },
    ],
  });
  if (!values) return false;
  try {
    const { token, url } = await post('agent', values);
    const setup = `Persona MCP server\nURL: ${url}\nHeader: Authorization: Bearer ${token}`;
    const wanted = await ask({
      title: 'Copy this now',
      description: `The key is shown only once. In the agent, add an MCP server with the URL ${url} and the header "Authorization: Bearer ${token}".`,
      confirm: 'Copy',
    });
    if (wanted) await copy(setup);
    return true;
  } catch (error) {
    failed(error);
    return false;
  }
}

export async function changePassword() {
  const values = await ask({
    title: 'Change password',
    description: 'Every other device is signed out and every agent is disconnected.',
    confirm: 'Change password',
    danger: true,
    fields: [
      { name: 'current', label: 'Current password', type: 'password', autocomplete: 'current-password' },
      { name: 'new', label: 'New password (12 characters or more)', type: 'password', autocomplete: 'new-password' },
    ],
  });
  if (!values) return false;
  try {
    await post('password', values);
    toast('Password changed');
    return true;
  } catch (error) {
    failed(error);
    return false;
  }
}

export async function exportFiles() {
  try {
    await flushAll();
    saveBlob(await get('export'), 'persona.zip');
  } catch (error) {
    failed(error);
  }
}

export async function signOut() {
  try {
    await flushAll();
    await post('logout');
    forget();
    location.assign('/');
  } catch (error) {
    failed(error);
  }
}
