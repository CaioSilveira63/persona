<script>
  import { get, post, query } from '../lib/api.js';
  import { flushAll } from '../lib/saver.js';
  import { dateTime } from '../lib/time.js';
  import { failed, toast } from '../lib/toast.svelte.js';
  import { loadTree } from '../lib/tree.svelte.js';
  import { ui } from '../lib/ui.svelte.js';
  import Icon from '../ui/Icon.svelte';
  import Overlay from '../ui/Overlay.svelte';

  let versions = $state(null);
  let shown = $state(null);

  const isImage = $derived(/^image\/(png|jpeg|webp|gif)$/.test(shown?.type ?? ''));

  const ops = { write: 'edited', edit: 'edited', rm: 'deleted', mv: 'moved', restore: 'restored', link: 'updated a link', project: 'changed the project' };

  $effect(() => {
    versions = null;
    shown = null;
    if (ui.history) load(ui.history.path);
  });

  async function load(path) {
    try {
      await flushAll();
      versions = await query('history', { path });
    } catch (error) {
      failed(error);
    }
  }

  async function show(id) {
    try {
      shown = await get('version?id=' + id);
    } catch (error) {
      failed(error);
    }
  }

  async function restore() {
    try {
      await post('restore', { id: shown.id });
      toast('Version restored');
      ui.history = null;
      await loadTree();
    } catch (error) {
      failed(error);
    }
  }
</script>

{#if ui.history}
  <Overlay label="History" width="42.5rem" onclose={() => (ui.history = null)}>
    <header>
      <div>
        <h2>History</h2>
        <p>/{shown ? shown.path : ui.history.path}</p>
      </div>
      <button class="icon-btn" aria-label="Close" onclick={() => (ui.history = null)}><Icon name="close" /></button>
    </header>
    {#if shown}
      <p class="when">As it was before {dateTime(shown.at)}</p>
      {#if isImage}
        <img src="/api/web/stored?version={shown.id}" alt={shown.path} />
      {:else if shown.type}
        <p><a href="/api/web/stored?version={shown.id}&download=1" download>Download this version</a></p>
      {:else}
        <pre>{shown.content || '(empty)'}</pre>
      {/if}
      <div class="buttons">
        <button class="btn ink" onclick={restore}>Restore this version</button>
        <button class="btn bare" onclick={() => (shown = null)}>Back to the list</button>
      </div>
    {:else if versions?.length === 0}
      <p>No previous versions. They are kept for 90 days.</p>
    {:else}
      <ul class="rows">
        {#each versions ?? [] as version (version.id)}
          <li>
            <div>
              <div class="who">
                {version.by === 'web' ? 'You' : version.by} {ops[version.op] ?? version.op}{version.path === ui.history.path ? '' : ' /' + version.path}
              </div>
              {dateTime(version.at)}
            </div>
            <button class="btn bare" onclick={() => show(version.id)}>View</button>
          </li>
        {/each}
      </ul>
    {/if}
  </Overlay>
{/if}

<style>
  header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 1rem;
  }

  header p {
    margin-top: 0.25rem;
    overflow-wrap: anywhere;
  }

  header .icon-btn {
    margin: -0.25rem -0.625rem 0 0;
  }

  h2 {
    font-size: 2.125rem;
    letter-spacing: -0.04em;
  }

  .when,
  .who {
    font-weight: 600;
  }

  .who {
    font-size: 1.0625rem;
    overflow-wrap: anywhere;
  }

  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.5rem 0;
  }

  .rows > li + li {
    border-color: #9b8fe0;
  }

  li .btn {
    padding-right: 0.25rem;
    font-weight: 600;
  }

  img {
    max-width: 100%;
    max-height: 50vh;
    object-fit: contain;
  }

  p a {
    text-decoration: underline;
  }

  pre {
    max-height: 50vh;
    padding: 1.125rem 1.25rem;
    overflow: auto;
    background: var(--starlight);
    font-size: 0.9375rem;
    line-height: 1.6;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
</style>
