<script module lang="ts">
  export type GoTarget = { label: string; go: () => void } | { reason: string }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import GoToButton from './GoToButton.svelte'
  import ControlRow from './ControlRow.svelte'
  import ControlSlot from './ControlSlot.svelte'

  let { target, children }: { target: GoTarget; children: Snippet } = $props()
</script>

<ControlRow>
  {@render children()}
  <ControlSlot><GoToButton {target} /></ControlSlot>
</ControlRow>
