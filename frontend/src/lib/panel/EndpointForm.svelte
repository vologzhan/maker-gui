<script lang="ts">
  import type { TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import { endpointUpdate, httpMethod } from './requests'

  let { node }: { node: TreeNode } = $props()

  const METHODS = ['', 'GET', 'POST', 'PUT', 'PATCH', 'DELETE']

  const d = $derived(node.data as TreeEndpoint)
</script>

<div>
  <h2>Endpoint</h2>
  <Field
    label="Имя"
    value={d.name}
    missing={node.missing.includes('name')}
    onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { name: v as string })))}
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
</div>
