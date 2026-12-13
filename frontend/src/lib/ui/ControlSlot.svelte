<script lang="ts">
  import type { Snippet } from 'svelte'

  let { labeled = false, children }: { labeled?: boolean; children: Snippet } = $props()
</script>

<span class="control-slot">
  {#if labeled}<span class="label-line" aria-hidden="true">&nbsp;</span>{/if}
  <span class="control-line">{@render children()}</span>
</span>

<style>
  .control-slot {
    flex: none;
    display: inline-flex;
    flex-direction: column;
    gap: var(--label-gap);
  }
  .control-line {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
    min-height: var(--control-height);
  }
</style>
