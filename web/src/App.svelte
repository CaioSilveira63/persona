<script>
  import { onMount } from 'svelte';
  import { get, whenSignedOut } from './lib/api.js';
  import { closeAll, ui } from './lib/ui.svelte.js';
  import ConsentScreen from './screens/ConsentScreen.svelte';
  import Login from './screens/Login.svelte';
  import Shell from './screens/Shell.svelte';
  import Toasts from './ui/Toasts.svelte';

  // The sign-in screen for apps stands alone: it needs no session.
  const consent = location.pathname === '/oauth/authorize';
  let user = $state(undefined); // undefined while checking, null when signed out

  async function check() {
    try {
      user = await get('session');
    } catch {
      user = null;
    }
  }

  whenSignedOut(() => {
    closeAll();
    user = null;
  });
  onMount(() => {
    if (!consent) check();
  });
</script>

{#if consent}
  <ConsentScreen />
{:else if user === null}
  <Login onlogin={check} />
{:else if user}
  <Shell {user} />
{/if}

{#if !ui.dialog && !ui.history}<Toasts />{/if}
