<script lang="ts">
  import { TEXT } from '../dictionary'
  import type { Snippet } from 'svelte'

  let { columns, empty = false, children }: { columns: number; empty?: boolean; children: Snippet } = $props()
</script>

{#if empty}
  <p class="hint">{TEXT.empty}</p>
{:else}
  <ul class="row-grid" style="grid-template-columns: minmax(0, max-content) repeat({columns - 1}, max-content)">
    {@render children()}
  </ul>
{/if}

<style>
  .row-grid {
    display: grid;
    width: fit-content;
    max-width: 100%;
    column-gap: 1rem;
    font-size: var(--font-large);
    align-items: center;
    margin: 0.25rem 0 0.5rem;
    padding-left: 0;
    list-style: none;
  }
</style>
