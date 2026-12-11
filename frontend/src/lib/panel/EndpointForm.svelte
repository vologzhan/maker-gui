<script lang="ts">
  import ListAdd from './ListAdd.svelte'
  import type { TreeEndpoint } from '../../api/response/tree'
  import { endpoint } from '../../api/controller/endpoint'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import FieldTable from './FieldTable.svelte'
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
  <div class="field-row route">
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
      <div class="pair">
        <input
          type="text"
          disabled
          value={groupPath}
          aria-label={FIELD.groupPath}
          class="prefix"
          style:width={`calc(${groupPath.length}ch + var(--input-chrome))`}
        />
        <div class="suffix">
          <Field
            hideLabel
            label={FIELD.path}
            value={path.target}
            onsave={(v) => saveForm(() => endpoint.update(endpointUpdate(d, { path: v as string })))}
          />
        </div>
      </div>
    </div>
  </div>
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
  .route {
    column-gap: 12px;
  }
  .path-pair {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .title {
    color: var(--label);
  }
  .pair {
    display: flex;
    align-items: flex-start;
  }
  .prefix {
    background: var(--badge);
    color: var(--muted);
    border: 1px solid var(--border);
    border-right: none;
  }
  .suffix :global(input[type='text']) {
    border-style: solid;
    border-width: 1px;
    border-left: none;
  }
  .suffix :global(.field:not(.invalid):not(.warned):not(.missing) input[type='text']) {
    border-color: var(--border);
  }
</style>
