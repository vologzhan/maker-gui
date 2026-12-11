<script module lang="ts">
  export type GoTarget = { label: string; go: () => void } | { reason: string }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import GoToButton from './GoToButton.svelte'

  let { target, children }: { target: GoTarget; children: Snippet } = $props()
</script>

<span class="go-to-field">
  {@render children()}
  <GoToButton {target} />
</span>

<style>
  .go-to-field {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }
</style>
