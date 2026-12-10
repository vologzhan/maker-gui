<script lang="ts">
  import type { TreeNode } from '../tree'
  import ListRow from './ListRow.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import RowGrid from './RowGrid.svelte'

  let { node }: { node: TreeNode } = $props()

  const children = $derived(node.children)
</script>

<RowGrid columns={2} empty={children.length === 0}>
  {#each children as child (child.key)}
    <ListRow node={child}>
      {#snippet actions()}
        <RemoveNodeButton node={child} />
      {/snippet}
    </ListRow>
  {/each}
</RowGrid>
