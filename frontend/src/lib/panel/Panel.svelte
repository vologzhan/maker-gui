<script lang="ts">
  import { treeStore } from '../state.svelte'
  import ServicePanel from './ServicePanel.svelte'
  import SectionPanel from './SectionPanel.svelte'
  import EntityForm from './EntityForm.svelte'
  import AttributeForm from './AttributeForm.svelte'
  import ControllerForm from './ControllerForm.svelte'
  import EndpointForm from './EndpointForm.svelte'
  import DtoForm from './DtoForm.svelte'
  import FieldForm from './FieldForm.svelte'
</script>

<div class="panel">
  {#if treeStore.selected}
    {@const node = treeStore.selected}
    {#key node.key}
      {#if node.kind === 'service'}
        <ServicePanel {node} />
      {:else if node.kind === 'entities' || node.kind === 'controllers' || node.kind === 'dtos' || node.kind === 'request' || node.kind === 'response'}
        <SectionPanel {node} />
      {:else if node.kind === 'entity'}
        <EntityForm {node} />
      {:else if node.kind === 'attribute'}
        <AttributeForm {node} />
      {:else if node.kind === 'controller'}
        <ControllerForm {node} />
      {:else if node.kind === 'endpoint'}
        <EndpointForm {node} />
      {:else if node.kind === 'dto'}
        <DtoForm {node} />
      {:else if node.kind === 'field'}
        <FieldForm {node} />
      {/if}
    {/key}
  {:else}
    <p class="hint">Выберите элемент в дереве.</p>
  {/if}
</div>

<style>
  .panel {
    padding: 16px;
  }
  .hint {
    color: #7a8294;
  }
</style>
