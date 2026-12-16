<script lang="ts">
  import { untrack } from 'svelte'
  import type { TreeClient } from '../../api/response/tree'
  import { FIELD, TEXT } from '../dictionary'
  import { setIssueNode } from '../issues.svelte'
  import { checkOf, clientDtos, clientEndpointOf, controllerItems, refreshButton, retriesIgnored, selectedEndpointIds, sourceService, wholeNumberError, type FieldRow } from '../clients'
  import { refreshClient, renameClient, saveForm, selectClient, writeClient } from '../actions'
  import { fieldMessage, hasConfirm } from '../ui/fieldErrors'
  import EndpointSetting from './EndpointSetting.svelte'
  import Checkbox from '../ui/Checkbox.svelte'
  import ControlRow from '../ui/ControlRow.svelte'
  import Message from '../ui/Message.svelte'
  import { treeStore } from '../state.svelte'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import NameField from './NameField.svelte'
  import PageHeader from './PageHeader.svelte'
  import TextButton from './TextButton.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const data = $derived(node.data as TreeClient)
  const source = $derived(sourceService(treeStore.roots, data.source_id))
  const picked = $derived(selectedEndpointIds(data))
  const refresh = $derived(refreshButton(data))
  const blocks = $derived(source ? clientDtos(source, data) : [])
  const controllers = $derived((source?.controllers ?? []).filter((c) => !c.draft && c.endpoints.some((e) => !e.draft)))

  const saveName = (name: string) => saveForm(() => renameClient(data, name))
  const saveSetting = (change: Parameters<typeof writeClient>[1]) => saveForm(() => writeClient(data, change))
  const toggle = (id: string, selected: boolean) => void selectClient(node, [{ id, selected }])
</script>

{#snippet fieldRows(rows: FieldRow[], depth: number)}
  {#each rows as row (row.field.id)}
    <div class="row" style:padding-left="{depth * 1.25}rem">
      <Checkbox
        label={row.field.name}
        text={row.field.name}
        checked={row.checked}
        disabled={row.locked}
        onchange={(selected) => toggle(row.field.id, selected)}
      />
    </div>
    {@render fieldRows(row.nested, depth + 1)}
  {/each}
{/snippet}

<div class="client">
  <PageHeader {node} />
  <div class="block">
    <NameField
      name={data.name}
      message={fieldMessage(data.errors, 'name')}
      review={hasConfirm(data.errors, 'name')}
      onsave={saveName}
    />
    {#if data.source_id === null && data.source !== ''}
      <Message text={TEXT.clientSourceMissing} />
    {:else}
      <p class="source">{TEXT.clientSourceOf(data.source)}</p>
    {/if}
    <ControlRow>
      <Field label={FIELD.url} value={data.url} message={fieldMessage(data.errors, 'url')} review={hasConfirm(data.errors, 'url')} onsave={(url) => saveSetting({ url: String(url) })} />
    </ControlRow>
    <ControlRow>
      <Field
        label={FIELD.timeout}
        value={String(data.timeout_ms)}
        check={(text) => wholeNumberError(text, false)}
        message={fieldMessage(data.errors, 'timeout_ms')} review={hasConfirm(data.errors, 'timeout_ms')}
        onsave={(timeout) => saveSetting({ timeout_ms: Number(timeout) })}
      />
    </ControlRow>
    <ControlRow>
      <Field
        label={FIELD.retries}
        value={String(data.retries)}
        check={(text) => wholeNumberError(text, false)}
        message={fieldMessage(data.errors, 'retries')} review={hasConfirm(data.errors, 'retries')}
        onsave={(retries) => saveSetting({ retries: Number(retries) })}
      />
    </ControlRow>
  </div>

  {#if refresh.visible}
    <div class="block">
      <Message text={TEXT.clientStale} warning />
      <ul>
        {#each data.stale as item, i (i)}<li>{TEXT.staleLine(item.kind, item.change, item.text)}</li>{/each}
      </ul>
      <div class="action">
        <TextButton text={TEXT.clientUpdate} disabled={refresh.disabled} onclick={() => void refreshClient(node)} />
      </div>
    </div>
  {/if}

  <h3>{TEXT.clientEndpoints}</h3>
  {#if controllers.length === 0}
    <p>{TEXT.clientNoItems}</p>
  {/if}
  {#each controllers as controller (controller.id)}
    {@const written = controller.endpoints.filter((e) => !e.draft)}
    {@const state = checkOf(written, picked)}
    <div class="controller">
      <Checkbox
        label={controller.name}
        text={controller.name}
        checked={state === 'all'}
        indeterminate={state === 'some'}
        onchange={(selected) => void selectClient(node, controllerItems(written, selected))}
      />
      {#each written as endpoint (endpoint.id)}
        {@const method = clientEndpointOf(data, endpoint.id)}
        <div class="row endpoint">
          <Checkbox
            label={endpoint.full_path}
            text={`${endpoint.method} ${endpoint.full_path}`}
            checked={picked.has(endpoint.id)}
            onchange={(selected) => toggle(endpoint.id, selected)}
          />
          {#if retriesIgnored(endpoint.method)}<span class="hint">{TEXT.clientNoSharedRetries}</span>{/if}
        </div>
        {#if method}
          <div class="settings">
            <ControlRow><EndpointSetting method={method} client={data} kind="timeout_ms" /></ControlRow>
            <ControlRow><EndpointSetting method={method} client={data} kind="retries" /></ControlRow>
          </div>
        {/if}
      {/each}
    </div>
  {/each}

  <h3>{TEXT.clientFields}</h3>
  {#each blocks as block (block.dto.id)}
    <div class="dto">
      <p>{block.dto.name}</p>
      {@render fieldRows(block.rows, 0)}
    </div>
  {/each}
</div>

<style>
  .client {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }
  .block,
  .controller,
  .dto {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
  }
  .action {
    display: flex;
  }
  .row {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .endpoint {
    padding-left: 1.5rem;
  }
  .settings {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
    padding-left: 3rem;
  }
  .hint,
  .source {
    color: var(--muted);
    font-size: var(--font-base);
    margin: 0;
  }
  h3 {
    margin: 0.5rem 0 0;
  }
  p {
    margin: 0;
  }
  ul {
    margin: 0;
    padding-left: 1.25rem;
  }
</style>
