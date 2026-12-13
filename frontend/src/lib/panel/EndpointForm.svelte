<script lang="ts">
  import { untrack } from 'svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import { setIssueNode } from '../issues.svelte'
  import ListAdd from './ListAdd.svelte'
  import type { TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { saveForm } from '../actions'
  import { type TreeNode } from '../tree'
  import NameField from './NameField.svelte'
  import MethodField from '../ui/MethodField.svelte'
  import FieldTable from './FieldTable.svelte'
  import PathPair from './PathPair.svelte'
  import ControlRow from '../ui/ControlRow.svelte'
  import SplitColumns from '../ui/SplitColumns.svelte'
  import PageHeader from './PageHeader.svelte'
  import SectionHeader from './SectionHeader.svelte'
  import ActionButton from '../ui/ActionButton.svelte'
  import { FIELD } from '../dictionary'
  import { fieldAction } from '../nodeActions'
  import { ancestor, endpointDtoNames, hasFieldsOf } from './fieldRows'
  import type { TreeController } from '../../api/response/tree'
  import { endpointUpdate } from './requests'
  import { ENDPOINT_PATH } from '../follow'
  import { follower } from '../follow.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const d = $derived(node.data as TreeEndpoint)
  const withFields = $derived(hasFieldsOf(node))
  const dtoNames = $derived(endpointDtoNames(node))
  const groupPath = $derived((ancestor(node, 'controller')?.data as TreeController | undefined)?.path ?? '')
  const path = follower(ENDPOINT_PATH, () => d.name, () => d.path)
</script>

<div>
  <PageHeader {node} />
  <NameField
    name={d.name}
    message={fieldMessage(node.errors, 'name')}
    oninput={path.input}
    onsave={(name) => saveForm(() => endpoint.update(endpointUpdate(d, { name })))}
  />
  <ControlRow gap="large">
    <MethodField {node} />
    <div class="path-pair">
      <span class="title">{FIELD.path}</span>
      <PathPair prefix={groupPath} value={path.target} message={fieldMessage(node.errors, 'path')} onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { path: v })))} />
    </div>
  </ControlRow>
  {#if withFields}
    <SplitColumns>
      {#snippet first()}
        <SectionHeader level="h3" heading={FIELD.request} />
        <FieldTable part="request" fields={d.request} {dtoNames} />
        <ListAdd><ActionButton action={fieldAction(node, 'request')} /></ListAdd>
      {/snippet}
      {#snippet second()}
        <SectionHeader level="h3" heading={FIELD.response} />
        <FieldTable part="response" fields={d.response} {dtoNames} />
        <ListAdd><ActionButton action={fieldAction(node, 'response')} /></ListAdd>
      {/snippet}
    </SplitColumns>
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
</style>
