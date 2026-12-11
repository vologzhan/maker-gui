<script lang="ts">
  import type { Snippet } from 'svelte'

  let { children }: { children: Snippet } = $props()
</script>

<div class="list-add">{@render children()}</div>

<style>
  .list-add {
    display: flex;
    align-items: center;
    gap: 12px;
    margin: 4px 0 12px;
  }
</style>
