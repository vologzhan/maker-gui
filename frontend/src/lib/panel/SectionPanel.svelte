<script lang="ts">
  import { m2mCreateAction, panelCreate, runCreate } from '../actions'
  import AddButton from '../AddButton.svelte'
  import type { TreeNode } from '../tree'
  import ChildList from './ChildList.svelte'
  import CreateButton from './CreateButton.svelte'
  import GroupList from './GroupList.svelte'
  import PageHeader from './PageHeader.svelte'

  let { node }: { node: TreeNode } = $props()

  const create = $derived(panelCreate(node))
  const m2m = $derived(node.kind === 'entities' ? m2mCreateAction(node) : null)
</script>

<div class="section">
  <PageHeader {node}>
    {#snippet extra()}
      <CreateButton action={create} />
      {#if m2m}<AddButton kind="entity" text="+ many-to-many" onclick={() => runCreate(m2m)} />{/if}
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
