<script lang="ts">
  import { TEXT } from '../dictionary'
  import type { TreeNode } from '../tree'
  import CollapseList from '../ui/CollapseList.svelte'
  import ControllerFields from '../ui/ControllerFields.svelte'
  import EndpointTable from './EndpointTable.svelte'

  let { node }: { node: TreeNode } = $props()
</script>

<CollapseList {node} goToText={TEXT.goToController}>
  {#snippet head(child)}<ControllerFields hideLabel node={child} />{/snippet}
  {#snippet body(child)}<EndpointTable controller={child} />{/snippet}
</CollapseList>
