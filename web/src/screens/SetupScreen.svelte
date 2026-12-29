<script>
  import { post } from '../lib/api.js';
  import Field from '../ui/Field.svelte';
  import Notice from '../ui/Notice.svelte';
  import EntryLayout from './EntryLayout.svelte';

  // The code comes after the #, so it never reaches a server log.
  const code = location.hash.slice(1);
  let username = $state('');
  let password = $state('');
  let error = $state('');
  let busy = $state(false);

  async function submit(event) {
    event.preventDefault();
    busy = true;
    error = '';
    try {
      await post('setup', { code, username, password });
      location.replace('/');
    } catch (e) {
      error = e.message;
      busy = false;
    }
  }
</script>

<EntryLayout title="Welcome to Persona" phoneArt>
  {#snippet intro()}
    {#if code}Choose how you will sign in.{:else}Open the setup link Persona showed when it was installed.{/if}
  {/snippet}
  {#if code}
    <form onsubmit={submit}>
      {#if error}<Notice title={error} />{/if}
      <Field label="Username" autocomplete="username" maxlength="64" bind:value={username} required />
      <Field
        label="Password"
        type="password"
        autocomplete="new-password"
        minlength="12"
        maxlength="256"
        help="At least 12 characters."
        bind:value={password}
        required
      />
      <button class="btn light" disabled={busy}>Start</button>
    </form>
  {/if}
</EntryLayout>
