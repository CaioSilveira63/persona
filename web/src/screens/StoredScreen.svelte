<script>
  import { untrack } from 'svelte';
  import { replaceFile } from '../lib/actions.js';
  import { details, download, size, source } from '../lib/files.js';
  import { base } from '../lib/paths.js';
  import { dateTime } from '../lib/time.js';
  import { tree } from '../lib/tree.svelte.js';
  import Icon from '../ui/Icon.svelte';
  import Notice from '../ui/Notice.svelte';

  let { path } = $props();
  let file = $state(null);
  let problem = $state('');

  const image = $derived(file?.type.startsWith('image/') && file.type !== 'image/svg+xml');
  const pdf = $derived(file?.type === 'application/pdf');

  async function load() {
    try {
      file = await details(path);
      problem = '';
    } catch (error) {
      problem = error.message;
    }
  }

  $effect(() => {
    tree.nodes;
    untrack(load);
  });
</script>

<div class="page">
  {#if problem}<Notice title="Cannot open:">{problem}</Notice>{/if}
  {#if file}
    {#if image}<img src={source(path, { rev: file.rev })} alt={base(path)} />{/if}
    <div>
      <h2>{base(path)}</h2>
      <p class="muted">{size(file.size)}, changed {dateTime(file.updated)}</p>
    </div>
    <div class="buttons">
      {#if pdf}<a class="btn blue" href={source(path)} target="_blank" rel="noopener"><Icon name="eye" size={16} />Open</a>{/if}
      <button class="btn" onclick={() => download(source(path, { download: 1 }), base(path))}><Icon name="download" size={16} />Download</button>
      <button class="btn" onclick={() => replaceFile(path, file.rev)}><Icon name="upload" size={16} />Replace</button>
    </div>
  {/if}
</div>

<style>
  img {
    align-self: flex-start;
    max-width: 100%;
    max-height: 75vh;
    object-fit: contain;
  }

  h2 {
    margin-bottom: 0.375rem;
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }

  a.btn:hover {
    text-decoration: none;
  }
</style>
