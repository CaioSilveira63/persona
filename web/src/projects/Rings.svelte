<script>
  // One ring for each open task around the project; a thick ring is high priority.
  let { tasks, center, reach, step: widest, core } = $props();
  const step = $derived(Math.min(widest, reach / Math.max(tasks.length, 1)));
  const thick = $derived(Math.min(7, step * 0.45));
</script>

<svg width={center.width} height={center.height} fill="none" stroke="currentColor" aria-hidden="true">
  <circle cx={center.x} cy={center.y} r={core} fill="currentColor" stroke="none" />
  {#each tasks as task, i (task.created)}
    <circle cx={center.x} cy={center.y} r={core + step * (i + 1)} stroke-width={task.priority === 'high' ? thick : Math.min(2, thick)} />
  {/each}
</svg>

<style>
  svg {
    display: block;
    overflow: visible;
    pointer-events: none;
  }
</style>
