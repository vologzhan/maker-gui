<script lang="ts">
  import { panelCreate } from '../actions'
  import type { TreeNode } from '../tree'
  import ChildList from './ChildList.svelte'
  import CreateButton from './CreateButton.svelte'
  import GroupList from './GroupList.svelte'
  import PageHeader from './PageHeader.svelte'

  let { node }: { node: TreeNode } = $props()

  const create = $derived(panelCreate(node))
</script>

<div class="section">
  <PageHeader {node}>
    {#snippet extra()}
      <CreateButton action={create} />
    {/snippet}
  </PageHeader>
  {#if node.kind === 'controllers'}
    <GroupList {node} />
  {:else}
    <ChildList {node} />
  {/if}
</div>

<style>
  .section {
    font-size: 14px;
  }
</style>
