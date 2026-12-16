<script lang="ts">
  import { untrack } from 'svelte'
  import { fieldMessage, hasConfirm } from '../ui/fieldErrors'
  import { setIssueNode } from '../issues.svelte'
  import type { TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { renameItem, saveForm, writeChange } from '../actions'
  import { savedName } from '../savedName'
  import { endpointUsages, type TreeNode } from '../tree'
  import { treeStore } from '../state.svelte'
  import UsedBy from './UsedBy.svelte'
  import NameField from './NameField.svelte'
  import MethodField from '../ui/MethodField.svelte'
  import PathPair from './PathPair.svelte'
  import ControlRow from '../ui/ControlRow.svelte'
  import DtoSelect from '../ui/DtoSelect.svelte'
  import PageHeader from './PageHeader.svelte'
  import { FIELD, TEXT } from '../dictionary'
  import { ancestor, dtoSelectGroups } from './fieldRows'
  import { dtoTarget } from './goTo'
  import type { TreeClient, TreeController } from '../../api/response/tree'
  import { endpointUpdate } from './requests'
  import EndpointSetting from './EndpointSetting.svelte'
  import { retriesIgnored } from '../clients'
  import { openEndpointDto, saveEndpointDto } from './endpointDto'
  import { ENDPOINT_PATH } from '../follow'
  import { follower } from '../follow.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const d = $derived(node.data as TreeEndpoint)
  const groupPath = $derived((ancestor(node, 'controller')?.data as TreeController | undefined)?.path ?? '')
  const client = $derived(node.parent?.kind === 'client' ? (node.parent.data as TreeClient) : null)
  const usages = $derived(endpointUsages(treeStore.roots, d.id))

  const saveName = (name: string) => saveForm(() => renameItem(node, name))
  const savePath = (path: string) =>
    saveForm(() => writeChange('endpoint', savedName(d), d.id, (version, choices) => endpoint.update({ ...endpointUpdate(d, { path }), version, choices })))
  const path = follower(ENDPOINT_PATH, () => d.name, () => d.path)
</script>

<div>
  <PageHeader {node} />
  <NameField
    name={d.name}
    message={fieldMessage(node.errors, 'name')}
    oninput={path.input}
    review={hasConfirm(node.errors, 'name')}
    onsave={saveName}
  />
  <ControlRow gap="large">
    <MethodField {node} />
    <div class="path-pair">
      <span class="title">{FIELD.path}</span>
      <PathPair prefix={groupPath} value={path.target} message={fieldMessage(node.errors, 'path')} review={hasConfirm(node.errors, 'path')} onsave={savePath} />
    </div>
  </ControlRow>
  <ControlRow gap="large">
    <DtoSelect
      label={FIELD.request}
      value={d.request_id ?? ''}
      groups={dtoSelectGroups(node, 'request')}
      target={dtoTarget(node, d.request_id)}
      message={fieldMessage(node.errors, 'request_id')} review={hasConfirm(node.errors, 'request_id')}
      none
      oncreate={() => openEndpointDto(node, 'request')}
      onsave={(v) => saveEndpointDto(d, 'request', v)}
    />
    <DtoSelect
      label={FIELD.response}
      value={d.response_id ?? ''}
      groups={dtoSelectGroups(node, 'response')}
      target={dtoTarget(node, d.response_id)}
      message={fieldMessage(node.errors, 'response_id')} review={hasConfirm(node.errors, 'response_id')}
      none
      oncreate={() => openEndpointDto(node, 'response')}
      onsave={(v) => saveEndpointDto(d, 'response', v)}
    />
  </ControlRow>
  {#if client}
    <ControlRow gap="large">
      <EndpointSetting method={d} {client} kind="timeout_ms" />
      <EndpointSetting method={d} {client} kind="retries" />
    </ControlRow>
    {#if retriesIgnored(d.method)}<p class="hint">{TEXT.clientNoSharedRetries}</p>{/if}
  {:else}
    <UsedBy {usages} />
  {/if}
</div>

<style>
  .path-pair {
    flex: 0 1 45rem;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: var(--label-gap);
  }
  .title {
    color: var(--label);
  }
  .hint {
    color: var(--muted);
    margin: 0;
  }
</style>
