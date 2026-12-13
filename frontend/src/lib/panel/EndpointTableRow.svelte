<script lang="ts">
  import { untrack } from 'svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import { setIssueNode } from '../issues.svelte'
  import { FIELD, TEXT } from '../dictionary'
  import type { TreeController, TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { renameItem, saveForm } from '../actions'
  import { type TreeNode } from '../tree'
  import RowActions from '../ui/RowActions.svelte'
  import NameField from './NameField.svelte'
  import MethodField from '../ui/MethodField.svelte'
  import PathPair from './PathPair.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import { nodeTarget, dtoTarget } from './goTo'
  import { ancestor, dtoSelectGroups } from './fieldRows'
  import { endpointUpdate } from './requests'
  import DtoSelect from '../ui/DtoSelect.svelte'
  import { openEndpointDto, saveEndpointDto } from './endpointDto'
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
    <NameField
      hideLabel
      name={d.name}
      message={fieldMessage(node.errors, 'name')}
      oninput={path.input}
      onsave={(name) => saveForm(() => renameItem(node, name))}
    />
  </td>
  <td class="method">
    <MethodField hideLabel {node} />
  </td>
  <td>
    <PathPair prefix={groupPath} value={path.target} message={fieldMessage(node.errors, 'path')} onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { path: v })))} />
  </td>
  <td>
    <DtoSelect
      hideLabel
      label={FIELD.request}
      value={d.request_id ?? ''}
      groups={dtoSelectGroups(node, 'request')}
      target={dtoTarget(node, d.request_id)}
      message={fieldMessage(node.errors, 'request_id')}
      none
      oncreate={() => openEndpointDto(node, 'request')}
      onsave={(v) => saveEndpointDto(d, 'request', v)}
    />
  </td>
  <td>
    <DtoSelect
      hideLabel
      label={FIELD.response}
      value={d.response_id ?? ''}
      groups={dtoSelectGroups(node, 'response')}
      target={dtoTarget(node, d.response_id)}
      message={fieldMessage(node.errors, 'response_id')}
      none
      oncreate={() => openEndpointDto(node, 'response')}
      onsave={(v) => saveEndpointDto(d, 'response', v)}
    />
  </td>
  <td>
    <RowActions goTo={nodeTarget(node, TEXT.goToEndpoint)}><RemoveNodeButton {node} /></RowActions>
  </td>
</tr>
