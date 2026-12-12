<script lang="ts">
  import { treeStore } from '../state.svelte'
  import ServicePanel from './ServicePanel.svelte'
  import SectionPanel from './SectionPanel.svelte'
  import EntityForm from './EntityForm.svelte'
  import ControllerForm from './ControllerForm.svelte'
  import EndpointForm from './EndpointForm.svelte'
  import { backLink } from './backLink'
  import HomePanel from './HomePanel.svelte'
  import Message from '../ui/Message.svelte'
</script>

<div class="panel">
  {#if treeStore.selected && treeStore.selected.kind !== 'services'}
    {@const node = treeStore.selected}
    {@const back = backLink(node)}
    <div class="header">
      <button class="link back" onclick={() => treeStore.select(back.node)}>← {back.label}</button>
    </div>
    <div class="page">
      {#each node.errors.filter((e) => e.name === '') as error}<Message text={error.message} />{/each}
      {#key node.key}
        {#if node.kind === 'service'}
          <ServicePanel {node} />
        {:else if node.kind === 'entities' || node.kind === 'controllers'}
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
  {:else}
    <div class="home"><HomePanel services={treeStore.roots[0]?.children ?? []} /></div>
  {/if}
</div>

<style>
  .panel {
    padding: 16px;
  }
  .home {
    max-width: var(--content-width);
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
