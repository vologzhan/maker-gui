<script lang="ts">
  import { treeStore } from '../state.svelte'
  import ServicePanel from './ServicePanel.svelte'
  import SectionPanel from './SectionPanel.svelte'
  import EntityForm from './EntityForm.svelte'
  import ControllerForm from './ControllerForm.svelte'
  import EndpointForm from './EndpointForm.svelte'
  import MigrationBanner from './MigrationBanner.svelte'
  import { backLink } from './backLink'
  import HomePanel from './HomePanel.svelte'
</script>

<div class="panel">
  {#if treeStore.selected}
    {@const node = treeStore.selected}
    {@const back = backLink(node)}
    <button class="link back" onclick={() => treeStore.select(back.node)}>← {back.label}</button>
    <MigrationBanner {node} />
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
  {:else}
    <HomePanel services={treeStore.roots} />
  {/if}
</div>

<style>
  .panel {
    padding: 16px;
    max-width: var(--content-width);
  }
  .back {
    display: block;
    margin-bottom: 8px;
    font-size: 13px;
  }
</style>
