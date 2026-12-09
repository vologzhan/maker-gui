<script lang="ts">
  import { panelCreate } from '../actions'
  import { sectionTitle, type TreeNode } from '../tree'
  import ChildList from './ChildList.svelte'
  import CreateButton from './CreateButton.svelte'
  import GroupList from './GroupList.svelte'
  import SectionHeader from './SectionHeader.svelte'

  let { node }: { node: TreeNode } = $props()

  const create = $derived(panelCreate(node))
</script>

<div class="section">
  <SectionHeader heading={sectionTitle(node)}>
    {#snippet actions()}
      <CreateButton action={create} />
    {/snippet}
  </SectionHeader>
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
