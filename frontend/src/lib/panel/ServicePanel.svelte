<script lang="ts">
  import { untrack } from 'svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import { setIssueNode } from '../issues.svelte'
  import NameField from './NameField.svelte'
  import type { TreeService } from '../../api/response/tree'
  import { renameService, saveForm } from '../actions'
  import { hasConfirm } from '../ui/fieldErrors'
  import type { TreeNode } from '../tree'
  import ComposeBlock from './ComposeBlock.svelte'
  import MigrationBlock from './MigrationBlock.svelte'
  import SplitColumns from '../ui/SplitColumns.svelte'
  import PageHeader from './PageHeader.svelte'
  import SectionLinks from './SectionLinks.svelte'
  import TemplateField from './TemplateField.svelte'
  import ControlRow from '../ui/ControlRow.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const data = $derived(node.data as TreeService)
  const fixed = $derived(data.fixed)

  const saveName = (name: string) => saveForm(() => renameService(data, name))
</script>

<div class="service">
  <PageHeader {node}>
    {#snippet meta()}<div class="template"><ControlRow><TemplateField {node} /></ControlRow></div>{/snippet}
  </PageHeader>
  <SplitColumns ratio="aside">
    {#snippet first()}
      <NameField
        name={data.name}
        disabled={fixed}
        message={fieldMessage(node.errors, 'name')}
        review={hasConfirm(node.errors, 'name')}
        onsave={saveName}
      />
      <SectionLinks {node} />
      <ComposeBlock {node} />
    {/snippet}
    {#snippet second()}
      <MigrationBlock {node} />
    {/snippet}
  </SplitColumns>
</div>

<style>
  .template {
    height: var(--control-height);
  }
</style>
