<script lang="ts">
  import { removeNode } from '../actions'
  import RemoveConfirm from '../ui/RemoveConfirm.svelte'
  import { removeLabel } from '../dictionary'
  import type { TreeNode } from '../tree'

  let { node }: { node: TreeNode } = $props()

  const kind = $derived(node.kind === 'entities' || node.kind === 'controllers' || node.kind === 'services' ? null : node.kind)
</script>

{#if kind && node.menu !== 'none'}
  <RemoveConfirm label={removeLabel(kind)} onclick={() => void removeNode(node)} />
{/if}
