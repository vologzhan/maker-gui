<script lang="ts">
  import type { Snippet } from 'svelte'

  let { nested = false, children }: { nested?: boolean; children: Snippet } = $props()
</script>

{#if nested}
  <li class="list-add nested">{@render children()}</li>
{:else}
  <div class="list-add">{@render children()}</div>
{/if}

<style>
  .list-add {
    display: flex;
    align-items: center;
    gap: 12px;
    margin: 4px 0 12px;
  }
  .nested {
    grid-column: 1 / -1;
    margin: 0 0 4px;
    padding-left: 18px;
  }
</style>
