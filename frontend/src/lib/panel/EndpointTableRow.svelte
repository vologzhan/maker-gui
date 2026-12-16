<script lang="ts">
  import { untrack } from 'svelte'
  import { fieldMessage, hasConfirm } from '../ui/fieldErrors'
  import { setIssueNode } from '../issues.svelte'
  import { FIELD, TEXT } from '../dictionary'
  import type { TreeClient, TreeController, TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { renameItem, saveForm, writeChange } from '../actions'
  import { savedName } from '../savedName'
  import { type TreeNode } from '../tree'
  import RowActions from '../ui/RowActions.svelte'
  import NameField from './NameField.svelte'
  import MethodField from '../ui/MethodField.svelte'
  import PathPair from './PathPair.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import { nodeTarget, dtoTarget } from './goTo'
  import { ancestor, dtoSelectGroups } from './fieldRows'
  import EndpointSetting from './EndpointSetting.svelte'
  import { endpointUpdate } from './requests'
  import { retriesIgnored } from '../clients'
  import DtoSelect from '../ui/DtoSelect.svelte'
  import { openEndpointDto, saveEndpointDto } from './endpointDto'
  import { ENDPOINT_PATH } from '../follow'
  import { follower } from '../follow.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const d = $derived(node.data as TreeEndpoint)
  const groupPath = $derived((ancestor(node, 'controller')?.data as TreeController | undefined)?.path ?? '')
  const client = $derived(node.parent?.kind === 'client' ? (node.parent.data as TreeClient) : null)

  const saveName = (name: string) => saveForm(() => renameItem(node, name))
  const savePath = (path: string) =>
    saveForm(() => writeChange('endpoint', savedName(d), d.id, (version, choices) => endpoint.update({ ...endpointUpdate(d, { path }), version, choices })))
  const path = follower(ENDPOINT_PATH, () => d.name, () => d.path)
</script>

<tr data-row={node.key}>
  <td>
    <NameField
      hideLabel
      name={d.name}
      message={fieldMessage(node.errors, 'name')}
      oninput={path.input}
      review={hasConfirm(node.errors, 'name')}
      onsave={saveName}
    />
  </td>
  <td class="method">
    <MethodField hideLabel {node} />
  </td>
  <td>
    <PathPair prefix={groupPath} value={path.target} message={fieldMessage(node.errors, 'path')} review={hasConfirm(node.errors, 'path')} onsave={savePath} />
  </td>
  <td>
    <DtoSelect
      hideLabel
      label={FIELD.request}
      value={d.request_id ?? ''}
      groups={dtoSelectGroups(node, 'request')}
      target={dtoTarget(node, d.request_id)}
      message={fieldMessage(node.errors, 'request_id')} review={hasConfirm(node.errors, 'request_id')}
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
      message={fieldMessage(node.errors, 'response_id')} review={hasConfirm(node.errors, 'response_id')}
      none
      oncreate={() => openEndpointDto(node, 'response')}
      onsave={(v) => saveEndpointDto(d, 'response', v)}
    />
  </td>
  {#if client}
    <td><EndpointSetting method={d} {client} kind="timeout_ms" hideLabel /></td>
    <td>
      <EndpointSetting method={d} {client} kind="retries" hideLabel />
      {#if retriesIgnored(d.method)}<span class="hint">{TEXT.clientNoSharedRetries}</span>{/if}
    </td>
  {/if}
  <td>
    <RowActions goTo={nodeTarget(node, TEXT.goToEndpoint)}><RemoveNodeButton {node} /></RowActions>
  </td>
</tr>
