<script lang="ts">
  import { TEXT } from '../dictionary'
  import type { Snippet } from 'svelte'

  let { columns, empty = false, children }: { columns: number; empty?: boolean; children: Snippet } = $props()
</script>

{#if empty}
  <p class="hint">{TEXT.empty}</p>
{:else}
  <ul class="row-grid" style="grid-template-columns: repeat({columns}, max-content)">
    {@render children()}
  </ul>
{/if}

<style>
  .row-grid {
    display: grid;
    width: fit-content;
    max-width: 100%;
    column-gap: 16px;
    font-size: var(--font-large);
    align-items: center;
    margin: 4px 0 8px;
    padding-left: 0;
    list-style: none;
  }
</style>
