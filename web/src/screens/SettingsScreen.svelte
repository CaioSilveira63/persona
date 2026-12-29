<script>
  import { onMount } from 'svelte';
  import { get, post } from '../lib/api.js';
  import { ago, dateTime } from '../lib/time.js';
  import { failed } from '../lib/toast.svelte.js';
  import { ask } from '../lib/ui.svelte.js';
  import Integrate from '../settings/Integrate.svelte';
  import { changePassword, connectAgent, exportFiles, signOut } from '../settings/actions.js';
  import { downloadBackup, restoreBackup } from '../settings/backup.js';
  import Icon from '../ui/Icon.svelte';

  let { user } = $props();
  let data = $state(null);

  async function load() {
    try {
      data = await get('devices');
    } catch (error) {
      failed(error);
    }
  }

  async function revoke(kind, id, name, warning) {
    if (!(await ask({ title: `Disconnect ${name}?`, description: warning, confirm: 'Disconnect', danger: true }))) return;
    try {
      await post(kind + '/revoke', { id });
      await load();
    } catch (error) {
      failed(error);
    }
  }

  async function connect() {
    if (await connectAgent()) await load();
  }

  async function password() {
    if (await changePassword()) await load();
  }

  onMount(load);
</script>

{#snippet connection(name, about, when, disconnect)}
  <li>
    <div>
      <div class="name">{name}</div>
      <div class="muted small" title={when}>{about}</div>
    </div>
    {#if disconnect}<button class="disconnect" onclick={disconnect}>Disconnect</button>{/if}
  </li>
{/snippet}

<div class="page">
  <h1>Settings</h1>

  <Integrate url={user.url} onkey={connect} />

  <div class="columns">
    <section>
      <h2>AI agents and apps</h2>
      <ul class="rows">
        {#each data?.agents ?? [] as agent (agent.id)}
          {@render connection(
            agent.name,
            `Last interaction ${ago(agent.last_used)}, ${agent.app ? 'signed in' : 'access key'}, ends ${ago(agent.expires)}${agent.app ? ' if unused' : ''}`,
            dateTime(agent.expires),
            () => revoke('agent', agent.id, agent.name, 'It loses access to Persona right away.'),
          )}
        {/each}
      </ul>
      {#if data && !data.agents.length}<p class="muted">No agent is connected yet.</p>{/if}
    </section>

    <section>
      <h2>Devices signed in</h2>
      <ul class="rows">
        {#each data?.devices ?? [] as device (device.id)}
          {@render connection(
            device.label,
            `${device.current ? 'This device, last' : 'Last'} used ${ago(device.last_used)}, signed in ${ago(device.created)}`,
            dateTime(device.last_used),
            device.current ? null : () => revoke('device', device.id, device.label, 'That device will have to sign in again.'),
          )}
        {/each}
      </ul>
    </section>
  </div>

  <section>
    <h2>Backup</h2>
    <p class="muted">One file with your notes, projects, history and vault. Keep it private: only the vault in it is encrypted.</p>
    <div class="account">
      <button class="btn" onclick={downloadBackup}><Icon name="download" size={16} />Download backup</button>
      <button class="btn" onclick={restoreBackup}><Icon name="file" size={16} />Restore from a file</button>
    </div>
  </section>

  <section>
    <h2>Account</h2>
    <p class="muted">Signed in as {user.username}</p>
    <div class="account">
      <button class="btn" onclick={password}><Icon name="key" size={16} />Change password</button>
      <button class="btn" onclick={exportFiles}><Icon name="download" size={16} />Export all files</button>
      <button class="btn" onclick={signOut}><Icon name="exit" size={16} />Sign out</button>
    </div>
  </section>
</div>

<style>
  .columns {
    display: flex;
    flex-wrap: wrap;
    gap: 2.25rem 4.5rem;
  }

  .columns section {
    flex: 1 1 20rem;
    min-width: 0;
  }

  h2 {
    margin-bottom: 0.375rem;
  }

  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.75rem 0;
  }

  li > div {
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .name {
    font-size: 1.0625rem;
    font-weight: 500;
  }

  .disconnect {
    min-height: 2.75rem;
    color: #ff9a9a;
    font-weight: 500;
  }

  .disconnect:hover {
    text-decoration: underline;
    text-underline-offset: 0.25em;
  }

  .account {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    margin-top: 0.875rem;
  }
</style>
