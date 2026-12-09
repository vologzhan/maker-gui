<script lang="ts">
  import type { TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import FieldTable from './FieldTable.svelte'
  import PanelHeader from './PanelHeader.svelte'
  import { ancestor, endpointDtoNames, hasFieldsOf } from './fieldRows'
  import type { TreeController } from '../../api/response/tree'
  import { endpointUpdate, httpMethod } from './requests'
  import { hasNameEdit, nameInput } from '../names'

  let { node }: { node: TreeNode } = $props()

  const METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE']

  const d = $derived(node.data as TreeEndpoint)
  const withFields = $derived(hasFieldsOf(node))
  const dtoNames = $derived(endpointDtoNames(node))
  /** Путь группы (контроллера): серым префиксом перед путём endpoint (FAQ 10). */
  const groupPath = $derived((ancestor(node, 'controller')?.data as TreeController | undefined)?.path ?? '')
</script>

<div>
  <PanelHeader {node} heading="Endpoint" />
  <Field
    label="Имя"
    value={nameInput(d.default_name, d.name)}
    missing={node.missing.includes('name')}
    onsave={(v) => (hasNameEdit(d.default_name, v as string) ? saveForm(() => endpoint.update(endpointUpdate(d, { name: v as string }))) : Promise.resolve())}
  />
  <div class="route">
    <Field
      label="Метод"
      kind="select"
      options={METHODS}
      value={httpMethod(d.method)}
      missing={node.missing.includes('method')}
      onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { method: v as string })))}
    />
    <input type="text" disabled value={groupPath} aria-label="Путь группы" class="prefix" />
    <Field
      label="Путь"
      value={d.path}
      onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { path: v as string })))}
    />
  </div>
  {#if withFields}
    <h3>Request</h3>
    <FieldTable part="request" parentId={d.id} fields={d.request} {dtoNames} method={httpMethod(d.method)} />
    <h3>Response</h3>
    <FieldTable part="response" parentId={d.id} fields={d.response} {dtoNames} method={httpMethod(d.method)} />
  {/if}
</div>

<style>
  .route {
    display: flex;
    align-items: flex-end;
    gap: 0;
  }
  .prefix {
    background: #eef0f4;
    color: #7a8294;
    border-right: none;
  }
</style>
