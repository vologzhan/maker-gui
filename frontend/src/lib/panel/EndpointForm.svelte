<script lang="ts">
  import { untrack } from 'svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import { setIssueNode } from '../issues.svelte'
  import type { TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { renameItem, saveForm } from '../actions'
  import { type TreeNode } from '../tree'
  import NameField from './NameField.svelte'
  import MethodField from '../ui/MethodField.svelte'
  import PathPair from './PathPair.svelte'
  import ControlRow from '../ui/ControlRow.svelte'
  import DtoSelect from '../ui/DtoSelect.svelte'
  import PageHeader from './PageHeader.svelte'
  import { FIELD } from '../dictionary'
  import { ancestor, dtoSelectGroups } from './fieldRows'
  import { dtoTarget } from './goTo'
  import type { TreeController } from '../../api/response/tree'
  import { endpointUpdate } from './requests'
  import { openEndpointDto, saveEndpointDto } from './endpointDto'
  import { ENDPOINT_PATH } from '../follow'
  import { follower } from '../follow.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const d = $derived(node.data as TreeEndpoint)
  const groupPath = $derived((ancestor(node, 'controller')?.data as TreeController | undefined)?.path ?? '')
  const path = follower(ENDPOINT_PATH, () => d.name, () => d.path)
</script>

<div>
  <PageHeader {node} />
  <NameField
    name={d.name}
    message={fieldMessage(node.errors, 'name')}
    oninput={path.input}
    onsave={(name) => saveForm(() => renameItem(node, name))}
  />
  <ControlRow gap="large">
    <MethodField {node} />
    <div class="path-pair">
      <span class="title">{FIELD.path}</span>
      <PathPair prefix={groupPath} value={path.target} message={fieldMessage(node.errors, 'path')} onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { path: v })))} />
    </div>
  </ControlRow>
  <ControlRow gap="large">
    <DtoSelect
      label={FIELD.request}
      value={d.request_id ?? ''}
      groups={dtoSelectGroups(node, 'request')}
      target={dtoTarget(node, d.request_id)}
      message={fieldMessage(node.errors, 'request_id')}
      none
      oncreate={() => openEndpointDto(node, 'request')}
      onsave={(v) => saveEndpointDto(d, 'request', v)}
    />
    <DtoSelect
      label={FIELD.response}
      value={d.response_id ?? ''}
      groups={dtoSelectGroups(node, 'response')}
      target={dtoTarget(node, d.response_id)}
      message={fieldMessage(node.errors, 'response_id')}
      none
      oncreate={() => openEndpointDto(node, 'response')}
      onsave={(v) => saveEndpointDto(d, 'response', v)}
    />
  </ControlRow>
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
</style>
