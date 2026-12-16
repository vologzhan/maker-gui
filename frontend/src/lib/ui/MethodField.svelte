<script lang="ts">
  import { FIELD } from '../dictionary'
  import { fieldMessage, hasConfirm } from './fieldErrors'
  import type { TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { saveForm, writeChange } from '../actions'
  import { savedName } from '../savedName'
  import type { TreeNode } from '../tree'
  import Field from '../panel/Field.svelte'
  import { endpointUpdate, httpMethod, HTTP_METHODS } from '../panel/requests'

  let { node, hideLabel = false }: { node: TreeNode; hideLabel?: boolean } = $props()

  const d = $derived(node.data as TreeEndpoint)

  const save = (method: string) =>
    saveForm(() => writeChange('endpoint', savedName(d), d.id, (version, choices) => endpoint.update({ ...endpointUpdate(d, { method }), version, choices })))
</script>

<Field
  {hideLabel}
  label={FIELD.method}
  kind="select"
  options={HTTP_METHODS}
  value={httpMethod(d.method)}
  message={fieldMessage(node.errors, 'method')}
  review={hasConfirm(node.errors, 'method')}
  onsave={(v) => save(v as string)}
/>
