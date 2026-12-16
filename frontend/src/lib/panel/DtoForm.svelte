<script lang="ts">
  import { untrack } from 'svelte'
  import { setIssueNode } from '../issues.svelte'
  import { FIELD, TEXT } from '../dictionary'
  import GoToField from '../ui/GoToField.svelte'
  import UsedBy from './UsedBy.svelte'
  import { fieldMessage, hasConfirm } from '../ui/fieldErrors'
  import { refName } from '../fieldType'
  import { savedNodeName } from '../savedName'
  import { dtoUsages, usageLabel, type TreeNode } from '../tree'
  import Field from './Field.svelte'
  import DtoFields from './DtoFields.svelte'
  import DtoItemName from './DtoItemName.svelte'
  import PageHeader from './PageHeader.svelte'
  import { apiArea } from './fieldRows'
  import { nodeTarget } from './goTo'
  import { saveDtoFile } from './dtoSave'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const file = $derived(node.parent)
  const files = $derived(file?.parent?.children ?? [])
  const area = $derived(apiArea(node))
  const usages = $derived(area ? dtoUsages(area, node.id).map((n) => ({ node: n, label: usageLabel(n), draft: false })) : [])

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
  {#if file?.kind === 'dtoFile'}
    <GoToField target={nodeTarget(file, TEXT.goToFile)}>
      <Field label={FIELD.file} kind="select" options={files.map((f) => f.id)} optionLabel={fileLabel} value={file.id} message={fieldMessage(node.errors, 'file_id')} review={hasConfirm(node.errors, 'file_id')} onsave={(v) => moveTo(v as string)} />
    </GoToField>
  {/if}
  <DtoFields {node} />
  <UsedBy {usages} />
</div>
