<script lang="ts">
  import { treeStore } from '../state.svelte'
  import ServicePanel from './ServicePanel.svelte'
  import SectionPanel from './SectionPanel.svelte'
  import EntityForm from './EntityForm.svelte'
  import ControllerForm from './ControllerForm.svelte'
  import EndpointForm from './EndpointForm.svelte'
  import { backLink } from './backLink'
  import Message from '../ui/Message.svelte'
  import { servicesRoot } from '../tree'

  const emptyRoot = servicesRoot()
  const node = $derived(treeStore.selected ?? treeStore.roots[0] ?? emptyRoot)
</script>

<div class="panel">
  <div class="header">
    {#if node.kind !== 'services'}
      {@const back = backLink(node)}
      <button class="link back" onclick={() => treeStore.select(back.node)}>← {back.label}</button>
    {/if}
  </div>
  <div class="page">
    {#each node.errors.filter((e) => e.name === '') as error}<Message text={error.message} />{/each}
    {#key node.key}
      {#if node.kind === 'service'}
        <ServicePanel {node} />
      {:else if node.kind === 'services' || node.kind === 'entities' || node.kind === 'controllers'}
        <SectionPanel {node} />
      {:else if node.kind === 'entity'}
        <EntityForm {node} />
      {:else if node.kind === 'controller'}
        <ControllerForm {node} />
      {:else if node.kind === 'endpoint'}
        <EndpointForm {node} />
      {/if}
    {/key}
  </div>
</div>

<style>
  .panel {
    padding: 16px;
  }
  .page {
    margin: 0 -8px;
    padding: 0 8px 8px;
    border-radius: 6px;
    max-width: var(--content-width);
  }
  .header {
    position: relative;
    display: flex;
    align-items: center;
    gap: 16px;
    height: var(--header-height);
    margin-bottom: 8px;
  }
  .back {
    flex: none;
  }
</style>
