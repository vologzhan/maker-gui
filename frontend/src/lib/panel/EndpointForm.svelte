<script lang="ts">
  import type { TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import FieldTable from './FieldTable.svelte'
  import { endpointDtoNames, hasFieldsOf } from './fieldRows'
  import { endpointUpdate, httpMethod } from './requests'
  import { hasNameEdit, nameInput } from '../names'

  let { node }: { node: TreeNode } = $props()

  const METHODS = ['', 'GET', 'POST', 'PUT', 'PATCH', 'DELETE']

  const d = $derived(node.data as TreeEndpoint)
  const withFields = $derived(hasFieldsOf(node))
  const dtoNames = $derived(endpointDtoNames(node))
</script>

<div>
  <h2>Endpoint</h2>
  <Field
    label="Имя"
    value={nameInput(d.default_name, d.name)}
    missing={node.missing.includes('name')}
    onsave={(v) => (hasNameEdit(d.default_name, v as string) ? saveForm(() => endpoint.update(endpointUpdate(d, { name: v as string }))) : Promise.resolve())}
  />
  <Field
    label="Метод"
    kind="select"
    options={METHODS}
    value={httpMethod(d.method)}
    missing={node.missing.includes('method')}
    onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { method: v as string })))}
  />
  <Field
    label="Путь"
    value={d.path}
    onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { path: v as string })))}
  />
  {#if withFields}
    <h3>Request</h3>
    <FieldTable part="request" parentId={d.id} fields={d.request} {dtoNames} />
    <h3>Response</h3>
    <FieldTable part="response" parentId={d.id} fields={d.response} {dtoNames} />
  {/if}
</div>
