<script lang="ts">
  import { FIELD } from '../dictionary'
  import { fieldMessage } from './fieldErrors'
  import type { TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import Field from '../panel/Field.svelte'
  import { endpointUpdate, httpMethod, HTTP_METHODS } from '../panel/requests'

  let { node, hideLabel = false }: { node: TreeNode; hideLabel?: boolean } = $props()

  const d = $derived(node.data as TreeEndpoint)
</script>

<Field
  {hideLabel}
  label={FIELD.method}
  kind="select"
  options={HTTP_METHODS}
  value={httpMethod(d.method)}
  message={fieldMessage(node.errors, 'method')}
  onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { method: v as string })))}
/>
