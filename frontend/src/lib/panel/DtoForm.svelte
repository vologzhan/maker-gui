<script lang="ts">
  import { untrack } from 'svelte'
  import { setIssueNode } from '../issues.svelte'
  import { FIELD, TEXT } from '../dictionary'
  import ControlRow from '../ui/ControlRow.svelte'
  import ControlSlot from '../ui/ControlSlot.svelte'
  import GoToButton from '../ui/GoToButton.svelte'
  import GoToField from '../ui/GoToField.svelte'
  import NodeName from '../ui/NodeName.svelte'
  import SectionHeader from './SectionHeader.svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import { refName } from '../fieldType'
  import { savedNodeName } from '../savedName'
  import { dtoUsages, usageLabel, type TreeNode } from '../tree'
  import Field from './Field.svelte'
  import DtoFields from './DtoFields.svelte'
  import DtoItemName from './DtoItemName.svelte'
  import PageHeader from './PageHeader.svelte'
  import { ancestor } from './fieldRows'
  import { nodeTarget } from './goTo'
  import { saveDtoFile } from './dtoSave'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const file = $derived(node.parent)
  const files = $derived(file?.parent?.children ?? [])
  const service = $derived(ancestor(node, 'service'))
  const usages = $derived(service ? dtoUsages(service, node.id) : [])

  function fileLabel(id: string): string {
    const f = files.find((n) => n.id === id)
    return f ? refName(savedNodeName(f), f.id) : id
  }

  function moveTo(id: string) {
    const target = files.find((n) => n.id === id)
    return target && target.id !== file?.id ? saveDtoFile(node, target) : Promise.resolve()
  }
</script>

<div>
  <PageHeader {node} />
  <DtoItemName {node} />
  {#if file}
    <GoToField target={nodeTarget(file, TEXT.goToFile)}>
      <Field label={FIELD.file} kind="select" options={files.map((f) => f.id)} optionLabel={fileLabel} value={file.id} message={fieldMessage(node.errors, 'file_id')} onsave={(v) => moveTo(v as string)} />
    </GoToField>
  {/if}
  <DtoFields {node} />
  <SectionHeader level="h3" heading={TEXT.usedBy} />
  {#each usages as usage (usage.key)}
    <ControlRow>
      <NodeName node={usage} label={usageLabel(usage)} />
      <ControlSlot><GoToButton target={nodeTarget(usage, usage.kind === 'endpoint' ? TEXT.goToEndpoint : TEXT.goToDto)} /></ControlSlot>
    </ControlRow>
  {:else}
    <p class="hint">{TEXT.notUsed}</p>
  {/each}
</div>
