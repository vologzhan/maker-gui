<script lang="ts">
  import type { TreeNode } from '../tree'
  import ListRow from './ListRow.svelte'
  import RowGrid from './RowGrid.svelte'

  let { node }: { node: TreeNode } = $props()
</script>

<RowGrid columns={1} empty={node.children.length === 0}>
  {#each node.children as child (child.key)}
    <ListRow node={child} />
  {/each}
</RowGrid>
