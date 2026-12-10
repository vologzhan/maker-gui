<script lang="ts">
  import NameField from './NameField.svelte'
  import ListAdd from './ListAdd.svelte'
  import type { TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import FieldTable from './FieldTable.svelte'
  import PageHeader from './PageHeader.svelte'
  import SectionHeader from './SectionHeader.svelte'
  import AddButton from '../AddButton.svelte'
  import { addField } from './create'
  import { ancestor, endpointDtoNames, hasFieldsOf } from './fieldRows'
  import type { TreeController } from '../../api/response/tree'
  import { endpointUpdate, httpMethod } from './requests'

  let { node }: { node: TreeNode } = $props()

  const METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE']

  const d = $derived(node.data as TreeEndpoint)
  const withFields = $derived(hasFieldsOf(node))
  const dtoNames = $derived(endpointDtoNames(node))
  /** Путь группы (контроллера): серым префиксом перед путём endpoint (FAQ 10). */
  const groupPath = $derived((ancestor(node, 'controller')?.data as TreeController | undefined)?.path ?? '')
</script>

<div>
  <PageHeader {node} />
  <NameField
    name={d.name}
    defaultName={d.default_name}
    missing={node.missing.includes('name')}
    onsave={(name) => saveForm(() => endpoint.update(endpointUpdate(d, { name })))}
  />
  <div class="field-row route">
    <Field
      label="Метод"
      kind="select"
      options={METHODS}
      value={httpMethod(d.method)}
      missing={node.missing.includes('method')}
      onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { method: v as string })))}
    />
    <div class="path-pair">
      <span class="title">Путь</span>
      <div class="pair">
        <input type="text" disabled value={groupPath} aria-label="Путь группы" class="prefix" />
        <Field
          hideLabel
          label="Путь"
          value={d.path}
          onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { path: v as string })))}
        />
      </div>
    </div>
  </div>
  {#if withFields}
    <SectionHeader level="h3" heading="Request" />
    <FieldTable part="request" fields={d.request} {dtoNames} />
    <ListAdd><AddButton kind="field" onclick={() => addField(d.id, 'request', httpMethod(d.method), dtoNames)} /></ListAdd>
    <SectionHeader level="h3" heading="Response" />
    <FieldTable part="response" fields={d.response} {dtoNames} />
    <ListAdd><AddButton kind="field" onclick={() => addField(d.id, 'response', httpMethod(d.method), dtoNames)} /></ListAdd>
  {/if}
</div>

<style>
  .route {
    column-gap: 12px;
  }
  .path-pair {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 13px;
  }
  .title {
    color: var(--label);
  }
  .pair {
    display: flex;
    align-items: flex-end;
  }
  .prefix {
    background: var(--badge);
    color: var(--muted);
    border-right: none;
  }
</style>
