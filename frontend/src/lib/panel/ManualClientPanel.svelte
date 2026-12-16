<script lang="ts">
  import { untrack } from 'svelte'
  import type { TreeClient } from '../../api/response/tree'
  import { ENTITY, FIELD } from '../dictionary'
  import { setIssueNode } from '../issues.svelte'
  import { renameClient, saveForm, writeClient } from '../actions'
  import { wholeNumberError } from '../clients'
  import { fieldMessage, hasConfirm } from '../ui/fieldErrors'
  import ControlRow from '../ui/ControlRow.svelte'
  import type { TreeNode } from '../tree'
  import EndpointTable from './EndpointTable.svelte'
  import Field from './Field.svelte'
  import FileDtos from './FileDtos.svelte'
  import NameField from './NameField.svelte'
  import PageHeader from './PageHeader.svelte'
  import SectionHeader from './SectionHeader.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const data = $derived(node.data as TreeClient)
  const sections = $derived(node.children.filter((c) => c.kind === 'dtoSection'))

  const saveName = (name: string) => saveForm(() => renameClient(data, name))
  const saveSetting = (change: Parameters<typeof writeClient>[1]) => saveForm(() => writeClient(data, change))
</script>

<div class="client">
  <PageHeader {node} />
  <NameField
    name={data.name}
    message={fieldMessage(data.errors, 'name')}
    review={hasConfirm(data.errors, 'name')}
    onsave={saveName}
  />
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
    <Field label={FIELD.retries} value={String(data.retries)} check={(text) => wholeNumberError(text, false)} message={fieldMessage(data.errors, 'retries')} review={hasConfirm(data.errors, 'retries')} onsave={(retries) => saveSetting({ retries: Number(retries) })} />
  </ControlRow>
  <SectionHeader level="h3" heading={ENTITY.endpoint.many} />
  <EndpointTable controller={node} />
  {#each sections as section (section.key)}
    <SectionHeader level="h3" heading={section.name} />
    <FileDtos node={section} />
  {/each}
</div>

<style>
  .client {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }
</style>
