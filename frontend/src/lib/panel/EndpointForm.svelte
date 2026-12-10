<script lang="ts">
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
  import { hasNameEdit, nameInput, namePlaceholder } from '../names'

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
  <Field
    label="Имя"
    value={nameInput(d.default_name, d.name)}
    placeholder={namePlaceholder(d.default_name, d.name)}
    missing={node.missing.includes('name')}
    onsave={(v) => (hasNameEdit(d.default_name, v as string) ? saveForm(() => endpoint.update(endpointUpdate(d, { name: v as string }))) : Promise.resolve())}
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
    <SectionHeader level="h3" heading="Request">
      {#snippet actions()}
        <AddButton kind="field" onclick={() => addField(d.id, 'request', httpMethod(d.method), dtoNames)} />
      {/snippet}
    </SectionHeader>
    <FieldTable part="request" fields={d.request} {dtoNames} />
    <SectionHeader level="h3" heading="Response">
      {#snippet actions()}
        <AddButton kind="field" onclick={() => addField(d.id, 'response', httpMethod(d.method), dtoNames)} />
      {/snippet}
    </SectionHeader>
    <FieldTable part="response" fields={d.response} {dtoNames} />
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
