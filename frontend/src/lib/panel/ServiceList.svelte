<script lang="ts">
  import { TEXT } from '../dictionary'
  import { fieldMessage } from '../ui/fieldErrors'
  import type { TreeService } from '../../api/response/tree'
  import { service } from '../../api/controller/service'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import RowActions from '../ui/RowActions.svelte'
  import CollapseBlock from './CollapseBlock.svelte'
  import NameField from './NameField.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import SectionLinks from './SectionLinks.svelte'
  import TemplateField from './TemplateField.svelte'
  import { nodeTarget } from './goTo'
  import { serviceUpdate } from './requests'

  let { node }: { node: TreeNode } = $props()
</script>

{#each node.children as child (child.key)}
  {@const data = child.data as TreeService}
  <CollapseBlock issueKey={child.key}>
    {#snippet head()}
      <NameField hideLabel name={data.name} disabled={data.fixed} message={fieldMessage(data.errors, 'name')} onsave={(name) => saveForm(() => service.update(serviceUpdate(data, { name })))} />
      <TemplateField node={child} />
    {/snippet}
    {#snippet actions()}
      <RowActions goTo={nodeTarget(child, TEXT.goToService)}><RemoveNodeButton node={child} /></RowActions>
    {/snippet}
    <SectionLinks service={child} />
  </CollapseBlock>
{:else}
  <p class="hint">{TEXT.empty}</p>
{/each}
