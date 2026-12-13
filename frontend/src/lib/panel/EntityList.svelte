<script lang="ts">
  import { TEXT } from '../dictionary'
  import { fieldMessage } from '../ui/fieldErrors'
  import type { TreeEntity } from '../../api/response/tree'
  import { renameEntity, saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import RowActions from '../ui/RowActions.svelte'
  import CollapseBlock from './CollapseBlock.svelte'
  import EntityColumns from './EntityColumns.svelte'
  import M2mRow from './M2mRow.svelte'
  import NameField from './NameField.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import { nodeTarget } from './goTo'

  let { node }: { node: TreeNode } = $props()
</script>

{#each node.children as child (child.key)}
  {@const data = child.data as TreeEntity}
  <CollapseBlock issueKey={child.key}>
    {#snippet head()}
      <NameField hideLabel name={data.name} message={fieldMessage(data.errors, 'name')} onsave={(name) => saveForm(() => renameEntity(data, name))} />
    {/snippet}
    {#snippet actions()}
      <RowActions goTo={nodeTarget(child, TEXT.goToTable)}><RemoveNodeButton node={child} /></RowActions>
    {/snippet}
    <M2mRow {data} section={node} />
    <EntityColumns node={child} />
  </CollapseBlock>
{:else}
  <p class="hint">{TEXT.empty}</p>
{/each}
