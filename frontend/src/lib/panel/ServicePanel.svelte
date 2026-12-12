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
  import ListRow from './ListRow.svelte'
  import MigrationBlock from './MigrationBlock.svelte'
  import PageHeader from './PageHeader.svelte'
  import RowGrid from './RowGrid.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const data = $derived(node.data as TreeService)
  const fixed = $derived(data.fixed)
  const sections = $derived(node.children.filter((c) => c.kind === 'controllers' || c.kind === 'entities'))
</script>

<div class="service">
  <PageHeader {node}>
    {#snippet meta()}<span class="template">{data.template}</span>{/snippet}
  </PageHeader>
  <Field
    label={FIELD.name}
    value={data.name}
    disabled={fixed}
    message={fieldMessage(node.errors, 'name')}
    onsave={(name) => saveForm(() => service.update(serviceUpdate(data, { name: name as string })))}
  />
  <RowGrid columns={3}>
    {#each sections as section (section.key)}
      <ListRow node={section}>
        {#snippet cells()}
          <span class="cell count">· {section.children.length}</span>
        {/snippet}
      </ListRow>
    {/each}
  </RowGrid>
  <ComposeBlock {node} />
  <MigrationBlock {node} />
</div>

<style>
  .template {
    color: var(--muted);
    font-size: var(--font-large);
  }
  .count {
    color: var(--muted);
    font-size: var(--font-base);
  }
</style>
