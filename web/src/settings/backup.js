import { saveBlob } from '../lib/actions.js';
import { get, post } from '../lib/api.js';
import { flushAll } from '../lib/saver.js';
import { failed, toast } from '../lib/toast.svelte.js';
import { ask } from '../lib/ui.svelte.js';

export async function downloadBackup() {
  try {
    await flushAll();
    const today = new Date().toLocaleDateString('sv'); // 2026-12-28
    saveBlob(await get('backup'), `persona-backup-${today}.db`);
  } catch (error) {
    failed(error);
  }
}

const pause = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

function chooseFile() {
  return new Promise((resolve) => {
    const input = document.createElement('input');
    input.type = 'file';
    input.onchange = () => resolve(input.files[0]);
    input.oncancel = () => resolve(null);
    input.click();
  });
}

/** Puts a downloaded backup back, waits for the server to start over and reloads. */
export async function restoreBackup() {
  const file = await chooseFile();
  if (!file) return;
  const sure = await ask({
    title: 'Restore this backup?',
    description: `Everything in Persona is replaced by what is in ${file.name}. Your password, devices and connected agents stay as they are.`,
    confirm: 'Restore',
    danger: true,
  });
  if (!sure) return;
  try {
    await flushAll();
    toast('Restoring');
    await post('backup/restore', file);
  } catch (error) {
    failed(error);
    return;
  }
  for (let i = 0; i < 20; i++) {
    await pause(1000);
    if (await get('session').catch(() => null)) break;
  }
  location.reload();
}
