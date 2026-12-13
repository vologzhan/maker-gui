<script lang="ts">
  import type { Snippet } from 'svelte'

  let { ratio = 'even', first, second }: { ratio?: 'even' | 'aside'; first: Snippet; second: Snippet } = $props()
</script>

<div class="columns {ratio}">
  <div>{@render first()}</div>
  <div>{@render second()}</div>
</div>

<style>
  .columns {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    column-gap: 2rem;
    align-items: start;
  }
  @container panel (min-width: 72rem) {
    .even {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .aside {
      grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
    }
    .aside > :last-child :global(.service-section) {
      margin-top: 0;
    }
    .aside > :last-child :global(.section-header) {
      margin-bottom: 1.125rem;
    }
    .aside > :last-child :global(h3) {
      margin: 0;
    }
  }
</style>
