<script lang="ts">
  import type { TreeNode } from '../tree'
  import ListRow from './ListRow.svelte'
  import RowGrid from './RowGrid.svelte'

  let { service }: { service: TreeNode } = $props()
</script>

<RowGrid columns={3} empty={service.children.length === 0}>
  {#each service.children as section (section.key)}
    <ListRow node={section}>
      {#snippet cells()}
        <span class="cell count">· {section.children.length}</span>
      {/snippet}
    </ListRow>
  {/each}
</RowGrid>

<style>
  .count {
    color: var(--muted);
    font-size: var(--font-base);
  }
</style>
