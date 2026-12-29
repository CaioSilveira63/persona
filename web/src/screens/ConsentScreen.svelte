<script>
  import { call } from '../lib/api.js';
  import { authorizeRequest } from '../lib/oauth.js';
  import Field from '../ui/Field.svelte';
  import Notice from '../ui/Notice.svelte';
  import EntryLayout from './EntryLayout.svelte';

  const request = authorizeRequest(location.search);
  const local = /^(localhost|127\.0\.0\.1|\[::1\])(:|$)/.test(request.host);

  let name = $state(request.name);
  let username = $state('');
  let password = $state('');
  let error = $state('');
  let busy = $state(false);
  let done = $state(false);

  async function submit(event) {
    event.preventDefault();
    busy = true;
    error = '';
    try {
      // Not under /api/web: it takes the password itself instead of a session.
      const reply = await call('POST', '/oauth/approve', { ...request.params, username, password, name: name.trim() });
      done = true;
      location.assign(reply.redirect);
    } catch (e) {
      error = e.message;
    }
    busy = false;
  }
</script>

<EntryLayout title="Connect to Persona">
  {#snippet intro()}
    {#if !request.host}
      This page opens when an app asks to connect. Start from your AI app.
    {:else if done}
      Connected. Taking you back…
    {:else}
      An app is asking for full access to your files and passwords. It will return to
      <strong>{local ? 'an app on this computer' : request.host}</strong>. Continue only if you started this.
    {/if}
  {/snippet}
  {#if request.host && !done}
    <form onsubmit={submit}>
      {#if error}<Notice title={error} />{/if}
      <Field
        label="Name for this connection"
        help="Shown on every change it makes, such as Claude or GPT."
        placeholder="Claude"
        maxlength={40}
        autocomplete="off"
        bind:value={name}
        required
      />
      <Field label="Username" autocomplete="username" bind:value={username} required />
      <Field label="Password" type="password" autocomplete="current-password" bind:value={password} required />
      <button class="btn light" disabled={busy}>Allow access</button>
    </form>
  {/if}
</EntryLayout>

<style>
  strong {
    color: var(--starlight);
    font-weight: 600;
  }
</style>
