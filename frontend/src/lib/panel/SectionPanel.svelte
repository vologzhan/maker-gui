<script lang="ts">
  import ListAdd from './ListAdd.svelte'
  import { m2mCreateAction, panelCreate } from '../actions'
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
  <PageHeader {node} />
  {#if node.kind === 'controllers'}
    <GroupList {node} />
  {:else}
    <ChildList {node} />
  {/if}
  {#if create || m2m}
    <ListAdd>
      <CreateButton action={create} />
      <CreateButton action={m2m} />
    </ListAdd>
  {/if}
</div>

<style>
  .section {
    font-size: var(--font-large);
  }
</style>
