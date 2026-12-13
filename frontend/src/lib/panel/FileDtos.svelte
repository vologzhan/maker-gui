<script lang="ts">
  import ActionButton from '../ui/ActionButton.svelte'
  import CollapseList from '../ui/CollapseList.svelte'
  import { TEXT } from '../dictionary'
  import { dtoAction } from '../nodeActions'
  import type { TreeNode } from '../tree'
  import DtoFields from './DtoFields.svelte'
  import DtoItemName from './DtoItemName.svelte'
  import ListAdd from './ListAdd.svelte'

  let { node }: { node: TreeNode } = $props()
</script>

<CollapseList {node} goToText={TEXT.goToDto}>
  {#snippet head(child)}<DtoItemName node={child} hideLabel />{/snippet}
  {#snippet body(child)}<DtoFields node={child} />{/snippet}
</CollapseList>
<ListAdd><ActionButton action={dtoAction(node)} /></ListAdd>
