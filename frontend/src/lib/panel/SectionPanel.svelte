<script lang="ts">
  import ListAdd from './ListAdd.svelte'
  import { reloadAction, sectionDraftCreates } from '../nodeActions'
  import type { TreeNode } from '../tree'
  import ActionButton from '../ui/ActionButton.svelte'
  import ActionRow from './ActionRow.svelte'
  import GroupList from './GroupList.svelte'
  import EntityList from './EntityList.svelte'
  import ServiceList from './ServiceList.svelte'
  import PageHeader from './PageHeader.svelte'
  import SectionLinks from './SectionLinks.svelte'

  let { node }: { node: TreeNode } = $props()

  const creates = $derived(sectionDraftCreates(node))
</script>

<div class="section">
  <PageHeader {node} />
  {#if node.kind === 'services'}
    <ActionRow group={{ title: null, items: [reloadAction()] }} />
    <ServiceList {node} />
  {:else if node.kind === 'api'}
    <SectionLinks {node} />
  {:else if node.kind === 'controllers'}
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
