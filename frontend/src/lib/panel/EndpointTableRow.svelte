<script lang="ts">
  import { untrack } from 'svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import { setIssueNode } from '../issues.svelte'
  import { FIELD, TEXT } from '../dictionary'
  import type { TreeController, TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { saveForm } from '../actions'
  import { type TreeNode } from '../tree'
  import RowActions from '../ui/RowActions.svelte'
  import Field from './Field.svelte'
  import PathPair from './PathPair.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import { nodeTarget } from './goTo'
  import { ancestor } from './fieldRows'
  import { endpointUpdate, httpMethod, HTTP_METHODS } from './requests'
  import { ENDPOINT_PATH } from '../follow'
  import { follower } from '../follow.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const d = $derived(node.data as TreeEndpoint)
  const groupPath = $derived((ancestor(node, 'controller')?.data as TreeController | undefined)?.path ?? '')
  const path = follower(ENDPOINT_PATH, () => d.name, () => d.path)
</script>

<tr data-row={node.key}>
  <td>
    <Field
      hideLabel
      label={FIELD.name}
      value={d.name}
      message={fieldMessage(node.errors, 'name')}
      oninput={path.input}
      onsave={(name) => saveForm(() => endpoint.update(endpointUpdate(d, { name: name as string })))}
    />
  </td>
  <td class="method">
    <Field
      hideLabel
      label={FIELD.method}
      kind="select"
      options={HTTP_METHODS}
      value={httpMethod(d.method)}
      message={fieldMessage(node.errors, 'method')}
      onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { method: v as string })))}
    />
  </td>
  <td>
    <PathPair prefix={groupPath} value={path.target} message={fieldMessage(node.errors, 'path')} onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { path: v })))} />
  </td>
  <td>
    <RowActions goTo={nodeTarget(node, TEXT.goToEndpoint)}><RemoveNodeButton {node} /></RowActions>
  </td>
</tr>

<style>
  td :global(input[type='text']:not(:disabled)) {
    width: var(--input-width);
  }
  td.method :global(select) {
    width: var(--input-width-narrow);
    font-weight: 600;
  }
</style>
