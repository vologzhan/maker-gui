<script lang="ts">
  import { removeNode } from '../actions'
  import RemoveConfirm from '../ui/RemoveConfirm.svelte'
  import { removeLabel, type ItemKind } from '../dictionary'
  import type { NodeKind, TreeNode } from '../tree'

  const ITEM_KIND: Partial<Record<NodeKind, ItemKind>> = { service: 'service', entity: 'entity', controller: 'controller', endpoint: 'endpoint', dtoFile: 'file', dto: 'dto', client: 'client' }

  let { node }: { node: TreeNode } = $props()

  const kind = $derived(ITEM_KIND[node.kind] ?? null)
</script>

{#if kind && node.menu !== 'none'}
  <RemoveConfirm label={removeLabel(kind)} onclick={() => void removeNode(node)} />
{/if}
