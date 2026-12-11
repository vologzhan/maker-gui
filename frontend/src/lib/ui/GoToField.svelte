<script module lang="ts">
  export type GoTarget = { label: string; go: () => void } | { reason: string }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import IconButton from '../IconButton.svelte'
  import { icons } from '../icons'

  let { target, children }: { target: GoTarget; children: Snippet } = $props()
</script>

<span class="go-to-field">
  {@render children()}
  <IconButton
    icon={icons.goTo}
    label={'go' in target ? target.label : target.reason}
    variant="neutral"
    disabled={!('go' in target)}
    onclick={() => 'go' in target && target.go()}
  />
</span>

<style>
  .go-to-field {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }
</style>
