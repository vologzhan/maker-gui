<script lang="ts">
  import { deleteNode } from '../actions'
  import RemoveConfirm from '../ui/RemoveConfirm.svelte'
  import { removeLabel } from '../dictionary'
  import { removeDialog } from '../removeDialog'
  import { countRemoved, type TreeNode } from '../tree'

  let { node }: { node: TreeNode } = $props()

  const kind = $derived(node.kind === 'entities' || node.kind === 'controllers' || node.kind === 'services' ? null : node.kind)
</script>

{#if kind && node.menu !== 'none'}
  <RemoveConfirm label={removeLabel(kind)} dialog={removeDialog(node, countRemoved(node))} onremove={() => void deleteNode(node)} />
{/if}
