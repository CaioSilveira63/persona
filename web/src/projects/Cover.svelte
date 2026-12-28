<script>
  import { base, href } from '../lib/paths.js';
  import { day, openTasks } from '../lib/projects.js';
  import { openProject, toSide } from '../lib/router.svelte.js';
  import Rings from './Rings.svelte';

  let { project } = $props();
  const name = $derived(base(project.path));
  const tasks = $derived(openTasks(project));
  const text = $derived(project.now?.text ?? project.description);

  function open(event) {
    if (event.shiftKey) return; // a new window
    event.preventDefault();
    openProject(project.path, toSide(event));
  }
</script>

<a href={'/p' + href(project.path)} onclick={open} style:background={project.look.background} style:color={project.look.color}>
  <span class="wide"><Rings {tasks} center={{ x: 300, y: 300, width: 360, height: 360 }} reach={text.length > 70 ? 130 : 200} step={36} core={24} /></span>
  <span class="narrow"><Rings {tasks} center={{ x: 130, y: 120, width: 190, height: 176 }} reach={90} step={15} core={10} /></span>
  <span class="top">
    <span class="name" style:--letters={name.length}>{name}</span>
    <span class="now">{text}</span>
  </span>
  <span class="foot">
    {#if project.now}<span>{day(project.now.at)}</span>{/if}
    <span>{tasks.length === 1 ? '1 open task' : `${tasks.length || 'No'} open tasks`}</span>
  </span>
</a>

<style>
  a {
    --focus: var(--starlight);
    container-type: inline-size;
    position: relative;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 1.5rem;
    min-height: 25.625rem;
    padding: 1.125rem 1.75rem 1.5rem;
    overflow: hidden;
  }

  a:hover {
    text-decoration: none;
  }

  a:hover .name {
    text-decoration: underline;
    text-decoration-thickness: 0.06em;
    text-underline-offset: 0.12em;
  }

  .top,
  .foot {
    position: relative;
    display: flex;
    flex-direction: column;
  }

  .top {
    gap: 0.75rem;
  }

  /* As large as the cover allows for the length of the name. */
  .name {
    font: 500 clamp(1.75rem, 165cqi / var(--letters), 4.5rem) / 1.1 var(--title);
    letter-spacing: -0.04em;
    overflow-wrap: anywhere;
  }

  .now {
    max-width: 20em;
    font-size: 1.25rem;
    font-weight: 500;
    line-height: 1.3;
    overflow-wrap: anywhere;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 5;
    line-clamp: 5;
    overflow: hidden;
  }

  .foot {
    font-size: 0.875rem;
    font-weight: 500;
  }

  .wide,
  .narrow {
    position: absolute;
    right: 0;
    bottom: 0;
  }

  .narrow {
    display: none;
  }

  @container view (max-width: 43.75rem) {
    a {
      min-height: 11rem;
      padding: 0.75rem 1.25rem 1rem;
      gap: 0.75rem;
    }

    .wide,
    .foot {
      display: none;
    }

    .narrow {
      display: block;
    }

    .top {
      gap: 0.375rem;
    }

    .name {
      font-size: clamp(1.5rem, 165cqi / var(--letters), 3.125rem);
    }

    .now {
      max-width: 13em;
      font-size: 1rem;
      -webkit-line-clamp: 4;
      line-clamp: 4;
    }
  }
</style>
