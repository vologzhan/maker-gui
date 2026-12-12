<script lang="ts">
  import { untrack } from 'svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import { setIssueNode } from '../issues.svelte'
  import { FIELD } from '../dictionary'
  import Field from './Field.svelte'
  import type { TreeService } from '../../api/response/tree'
  import { service } from '../../api/controller/service'
  import { saveForm } from '../actions'
  import { serviceUpdate } from './requests'
  import type { TreeNode } from '../tree'
  import ComposeBlock from './ComposeBlock.svelte'
  import MigrationBlock from './MigrationBlock.svelte'
  import PageHeader from './PageHeader.svelte'
  import SectionLinks from './SectionLinks.svelte'
  import TemplateField from './TemplateField.svelte'
  import ControlRow from '../ui/ControlRow.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const data = $derived(node.data as TreeService)
  const fixed = $derived(data.fixed)
</script>

<div class="service">
  <PageHeader {node}>
    {#snippet meta()}<div class="template"><ControlRow><TemplateField {node} /></ControlRow></div>{/snippet}
  </PageHeader>
  <Field
    label={FIELD.name}
    value={data.name}
    disabled={fixed}
    message={fieldMessage(node.errors, 'name')}
    onsave={(name) => saveForm(() => service.update(serviceUpdate(data, { name: name as string })))}
  />
  <SectionLinks service={node} />
  <ComposeBlock {node} />
  <MigrationBlock {node} />
</div>

<style>
  .template {
    height: var(--control-height);
  }
</style>
