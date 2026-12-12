<script lang="ts">
  import ListAdd from './ListAdd.svelte'
  import { sectionDraftCreates } from '../nodeActions'
  import type { TreeNode } from '../tree'
  import ActionButton from '../ui/ActionButton.svelte'
  import GroupList from './GroupList.svelte'
  import EntityList from './EntityList.svelte'
  import PageHeader from './PageHeader.svelte'

  let { node }: { node: TreeNode } = $props()

  const creates = $derived(sectionDraftCreates(node))
</script>

<div class="section">
  <PageHeader {node} />
  {#if node.kind === 'controllers'}
    <GroupList {node} />
  {:else}
    <EntityList {node} />
  {/if}
  {#if creates.length > 0}
    <ListAdd>
      {#each creates as action (action.text)}<ActionButton {action} />{/each}
    </ListAdd>
  {/if}
</div>

<style>
  .section {
    font-size: var(--font-large);
  }
</style>
