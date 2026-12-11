<script lang="ts">
  import { untrack } from 'svelte'
  import { setIssueNode } from '../issues.svelte'
  import ListAdd from './ListAdd.svelte'
  import type { TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import FieldTable from './FieldTable.svelte'
  import PathPair from './PathPair.svelte'
  import ControlRow from '../ui/ControlRow.svelte'
  import PageHeader from './PageHeader.svelte'
  import SectionHeader from './SectionHeader.svelte'
  import AddButton from '../ui/AddButton.svelte'
  import { FIELD, addProps } from '../dictionary'
  import { addField } from './create'
  import { ancestor, endpointDtoNames, hasFieldsOf } from './fieldRows'
  import type { TreeController } from '../../api/response/tree'
  import { endpointUpdate, httpMethod, HTTP_METHODS } from './requests'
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
  <Field
    label={FIELD.name}
    value={d.name}
    required
    missing={node.missing.includes('name')}
    oninput={path.input}
    onsave={(name) => saveForm(() => endpoint.update(endpointUpdate(d, { name: name as string })))}
  />
  <ControlRow gap="large">
    <Field
      label={FIELD.method}
      kind="select"
      options={HTTP_METHODS}
      value={httpMethod(d.method)}
      missing={node.missing.includes('method')}
      onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { method: v as string })))}
    />
    <div class="path-pair">
      <span class="title">{FIELD.path}</span>
      <PathPair prefix={groupPath} value={path.target} onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { path: v })))} />
    </div>
  </ControlRow>
  {#if withFields}
    <SectionHeader level="h3" heading={FIELD.request} />
    <FieldTable part="request" fields={d.request} {dtoNames} />
    <ListAdd><AddButton {...addProps('field')} onclick={() => addField(d.id, 'request', httpMethod(d.method), dtoNames)} /></ListAdd>
    <SectionHeader level="h3" heading={FIELD.response} />
    <FieldTable part="response" fields={d.response} {dtoNames} />
    <ListAdd><AddButton {...addProps('field')} onclick={() => addField(d.id, 'response', httpMethod(d.method), dtoNames)} /></ListAdd>
  {/if}
</div>

<style>
  .path-pair {
    display: flex;
    flex-direction: column;
    gap: var(--label-gap);
  }
  .title {
    color: var(--label);
  }
</style>
