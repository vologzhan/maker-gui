<script lang="ts">
  import { treeStore } from '../state.svelte'
  import ServicePanel from './ServicePanel.svelte'
  import SectionPanel from './SectionPanel.svelte'
  import EntityForm from './EntityForm.svelte'
  import ControllerForm from './ControllerForm.svelte'
  import EndpointForm from './EndpointForm.svelte'
  import DtoSectionPanel from './DtoSectionPanel.svelte'
  import FileForm from './FileForm.svelte'
  import DtoForm from './DtoForm.svelte'
  import ClientPanel from './ClientPanel.svelte'
  import ManualClientPanel from './ManualClientPanel.svelte'
  import { backLink } from './backLink'
  import Message from '../ui/Message.svelte'
  import { TEXT } from '../dictionary'
  import { isManualClient, servicesRoot } from '../tree'
  import PageHeader from './PageHeader.svelte'

  const emptyRoot = servicesRoot()
  const node = $derived(treeStore.selected ?? treeStore.roots[0] ?? emptyRoot)
</script>

<div class="panel">
  <div class="header">
    {#if node.kind !== 'services'}
      {@const back = backLink(node)}
      <button class="link back" title={back.label || undefined} onclick={() => treeStore.select(back.node)}>← {back.label || TEXT.noName}</button>
    {/if}
  </div>
  <div class="page">
    {#each node.errors.filter((e) => e.name === '') as error}<Message text={error.message} />{/each}
    {#key node.key}
      {#if node.kind === 'service'}
        <ServicePanel {node} />
      {:else if node.kind === 'services' || node.kind === 'api' || node.kind === 'entities' || node.kind === 'controllers' || node.kind === 'clients'}
        <SectionPanel {node} />
      {:else if node.kind === 'entity'}
        <EntityForm {node} />
      {:else if node.kind === 'controller'}
        <ControllerForm {node} />
      {:else if node.kind === 'endpoint'}
        <EndpointForm {node} />
      {:else if node.kind === 'dtoSection'}
        <DtoSectionPanel {node} />
      {:else if node.kind === 'dtoFile'}
        <FileForm {node} />
      {:else if node.kind === 'dto'}
        <DtoForm {node} />
      {:else if node.kind === 'client' && isManualClient(node)}
        <ManualClientPanel {node} />
      {:else if node.kind === 'client'}
        <ClientPanel {node} />
      {:else}
        <PageHeader {node} />
      {/if}
    {/key}
  </div>
</div>

<style>
  .panel {
    padding: 1rem;
  }
  .page {
    container: page / inline-size;
    margin: 0 -0.5rem;
    padding: 0 0.5rem 0.5rem;
    border-radius: 6px;
    max-width: var(--content-width);
  }
  .header {
    position: relative;
    display: flex;
    align-items: center;
    gap: 1rem;
    height: var(--header-height);
    margin-bottom: 0.5rem;
  }
  .back {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
