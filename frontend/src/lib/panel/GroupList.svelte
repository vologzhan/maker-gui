<script lang="ts">
  import { TEXT } from '../dictionary'
  import RowActions from '../ui/RowActions.svelte'
  import type { TreeNode } from '../tree'
  import CollapseBlock from './CollapseBlock.svelte'
  import ControllerFields from '../ui/ControllerFields.svelte'
  import EndpointTable from './EndpointTable.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import { nodeTarget } from './goTo'

  let { node }: { node: TreeNode } = $props()

  const groups = $derived(node.children.filter((c) => c.kind === 'controller'))
</script>

{#each groups as group (group.key)}
  <CollapseBlock issueKey={group.key}>
    {#snippet head()}<ControllerFields hideLabel node={group} />{/snippet}
    {#snippet actions()}
      <RowActions goTo={nodeTarget(group, TEXT.goToController)}><RemoveNodeButton node={group} /></RowActions>
    {/snippet}
    <EndpointTable controller={group} />
  </CollapseBlock>
{:else}
  <p class="hint">{TEXT.empty}</p>
{/each}
