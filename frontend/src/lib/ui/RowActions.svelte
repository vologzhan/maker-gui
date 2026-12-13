<script lang="ts">
  import type { Snippet } from 'svelte'
  import GoToButton from './GoToButton.svelte'
  import type { GoTarget } from './GoToField.svelte'

  let { goTo, children }: { goTo?: GoTarget | null; children?: Snippet } = $props()
</script>

<span class="row-actions">
  {#if goTo}
    <GoToButton target={goTo} />
  {:else if goTo === null}
    <span class="slot"><GoToButton target={{ reason: '' }} /></span>
  {/if}
  {@render children?.()}
</span>

<style>
  .row-actions {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
  }
  .slot {
    display: inline-flex;
    visibility: hidden;
  }
</style>
