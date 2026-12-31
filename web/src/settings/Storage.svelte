<script>
  import { onMount } from 'svelte';
  import { get, put } from '../lib/api.js';
  import { size } from '../lib/files.js';
  import { ago, dateTime } from '../lib/time.js';
  import { failed, toast } from '../lib/toast.svelte.js';
  import { ask } from '../lib/ui.svelte.js';
  import Icon from '../ui/Icon.svelte';
  import { chooseBackup, fullBackup, restoreBackup } from './backup.js';

  const MB = 2 ** 20;
  const GB = 2 ** 30;
  let storage = $state(null);

  async function load() {
    try {
      storage = await get('storage');
    } catch (error) {
      failed(error);
    }
  }

  async function change() {
    const { limits } = storage;
    const values = await ask({
      title: 'Storage limits',
      confirm: 'Save',
      fields: [
        { name: 'file', label: 'Largest file, in MB', inputmode: 'decimal', value: String(+(limits.file / MB).toFixed(2)) },
        { name: 'total', label: 'All files together, in GB', inputmode: 'decimal', value: String(+(limits.total / GB).toFixed(2)) },
      ],
    });
    if (!values) return;
    const [file, total] = [values.file, values.total].map((v) => Number(v.replace(',', '.')));
    if (!(file > 0 && total > 0)) return toast('Type a number', 'error');
    try {
      await put('storage', { file: Math.round(file * MB), total: Math.round(total * GB) });
      await load();
    } catch (error) {
      failed(error);
    }
  }

  onMount(() => {
    load();
    // The date of the last backup changes when a download ends.
    window.addEventListener('focus', load);
    return () => window.removeEventListener('focus', load);
  });
</script>

<section>
  <h2>Files</h2>
  {#if storage}
    <p class="muted">
      {size(storage.used)} of {size(storage.limits.total)} used, up to {size(storage.limits.file)} each. Deleted files count for 90 days, while you
      can restore them.
    </p>
    <progress max={storage.limits.total} value={storage.used} aria-label="Space used"></progress>
  {/if}
  <div class="buttons">
    <button class="btn" disabled={!storage} onclick={change}><Icon name="settings" size={16} />Change limits</button>
  </div>
</section>

<section>
  <h2>Backup</h2>
  <p class="muted">
    One encrypted file with your notes, files and vault. It opens only with the password you have today, so remember it even if you change it later.
    Persona keeps no copies: save the file somewhere safe.
  </p>
  {#if storage}
    <p class="muted" title={storage.last_backup ? dateTime(storage.last_backup) : undefined}>
      {storage.last_backup ? `Last backup ${ago(storage.last_backup)}.` : 'No backup yet.'}
      {#if !storage.can_backup}Sign out and in again first: backups are locked with your password.{/if}
    </p>
  {/if}
  <div class="buttons">
    <button class="btn blue" disabled={!storage?.can_backup} onclick={fullBackup}><Icon name="download" size={16} />Full backup</button>
    <button class="btn" disabled={!storage?.can_backup} onclick={chooseBackup}>Choose what to include</button>
    <button class="btn" onclick={restoreBackup}><Icon name="upload" size={16} />Restore from a file</button>
  </div>
</section>

<style>
  h2 {
    margin-bottom: 0.375rem;
  }

  progress {
    display: block;
    width: 100%;
    height: 0.5rem;
    margin-top: 0.875rem;
    border: 0;
    background: var(--field);
    appearance: none;
  }

  progress::-webkit-progress-bar {
    background: var(--field);
  }

  progress::-webkit-progress-value {
    background: var(--lilac);
  }

  progress::-moz-progress-bar {
    background: var(--lilac);
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    margin-top: 0.875rem;
  }
</style>
