import { get, post } from '../lib/api.js';
import { choose, download, send, size } from '../lib/files.js';
import { flushAll } from '../lib/saver.js';
import { dateTime } from '../lib/time.js';
import { failed, toast } from '../lib/toast.svelte.js';
import { ask } from '../lib/ui.svelte.js';

const kinds = [
  { name: 'notes', label: 'Notes, projects and their history' },
  { name: 'files', label: 'Files and their history' },
  { name: 'vault', label: 'Vault' },
];

/** Makes a backup and hands it to the browser. parts empty means everything. */
async function make(parts = '') {
  await flushAll();
  toast('Making the backup');
  await post('backup', { parts });
  download('/api/web/backup');
}

export async function fullBackup() {
  try {
    await make();
  } catch (error) {
    failed(error);
  }
}

export async function chooseBackup() {
  const values = await ask({
    title: 'Choose what to include',
    confirm: 'Download backup',
    fields: kinds.map((kind) => ({ ...kind, type: 'checkbox', value: true })),
  });
  if (!values) return;
  const parts = kinds.filter((kind) => values[kind.name]).map((kind) => kind.name);
  if (!parts.length) return toast('Choose at least one', 'error');
  try {
    await make(parts.join(','));
  } catch (error) {
    failed(error);
  }
}

/** Asks for the password until it opens the backup. Null when given up. */
async function unlock(upload) {
  let found = await post('backup/check', { upload });
  let password = '';
  let description = 'Type the password your Persona account had when this backup was made.';
  while (found.locked) {
    const values = await ask({
      title: 'Open the backup',
      description,
      confirm: 'Open',
      fields: [{ name: 'password', label: 'Password', type: 'password' }],
    });
    if (!values) return null;
    ({ password } = values);
    try {
      found = await post('backup/check', { upload, password });
    } catch (error) {
      if (!error.message.startsWith('wrong password')) throw error;
      description = 'That password does not open it. Use the one your account had when this backup was made.';
    }
  }
  return { ...found, password };
}

const pause = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

/** Puts back the parts of a backup file the person picks, then reloads. */
export async function restoreBackup() {
  const [file] = await choose();
  if (!file) return;
  try {
    toast(`Sending ${file.name} (${size(file.size)})`);
    const upload = await send(file);
    const backup = await unlock(upload);
    if (!backup) return;
    const amounts = { notes: `${backup.notes}`, files: `${backup.files}, ${size(backup.bytes)}`, vault: `${backup.entries}` };
    const offered = kinds.filter((kind) => backup.parts[kind.name]);
    const values = await ask({
      title: 'Restore this backup?',
      description: `${backup.old ? 'An older backup.' : `Made ${dateTime(backup.created)}.`} What you pick replaces what is in Persona now. Your password, devices and connected agents stay as they are.`,
      confirm: 'Restore',
      danger: true,
      fields: [
        ...offered.map((kind) => ({
          name: kind.name,
          label: backup.old ? kind.label : `${kind.label} (${amounts[kind.name]})`,
          type: 'checkbox',
          value: true,
        })),
        { name: 'first', label: 'Download a backup of what is here now first', type: 'checkbox', value: true },
      ],
    });
    if (!values) return;
    const parts = Object.fromEntries(offered.map((kind) => [kind.name, !!values[kind.name]]));
    if (!Object.values(parts).some(Boolean)) return toast('Choose at least one', 'error');
    if (values.first) {
      await make();
      const saved = await ask({
        title: 'Is the backup saved?',
        description: 'Wait until your browser finishes the download, then continue.',
        confirm: 'Restore now',
        danger: true,
      });
      if (!saved) return;
    }
    await flushAll();
    toast('Restoring');
    await post('backup/restore', { upload, password: backup.password, parts });
    for (;;) {
      await pause(1000);
      const status = await get('backup/status').catch((error) => {
        if (error.status) throw error;
        return { running: true }; // no connection for a moment
      });
      if (status.error) throw new Error(status.error);
      if (!status.running) break;
    }
    location.reload();
  } catch (error) {
    failed(error);
  }
}
