<script lang="ts">
  import { TEXT } from '../dictionary'
  import { fieldMessage, hasConfirm } from '../ui/fieldErrors'
  import type { TreeEntity } from '../../api/response/tree'
  import { renameEntity, saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import CollapseList from '../ui/CollapseList.svelte'
  import EntityColumns from './EntityColumns.svelte'
  import M2mRow from './M2mRow.svelte'
  import NameField from './NameField.svelte'

  let { node }: { node: TreeNode } = $props()
</script>

<CollapseList {node} goToText={TEXT.goToTable}>
  {#snippet head(child)}
    {@const data = child.data as TreeEntity}
    <NameField hideLabel name={data.name} message={fieldMessage(data.errors, 'name')} review={hasConfirm(data.errors, 'name')} onsave={(name) => saveForm(() => renameEntity(data, name))} />
  {/snippet}
  {#snippet body(child)}
    <M2mRow data={child.data as TreeEntity} section={node} />
    <EntityColumns node={child} />
  {/snippet}
</CollapseList>
