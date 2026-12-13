<script lang="ts">
  import type { Snippet } from 'svelte'
  import { TEXT } from '../dictionary'
  import type { TreeNode } from '../tree'
  import { nodeTarget } from '../panel/goTo'
  import RemoveNodeButton from '../panel/RemoveNodeButton.svelte'
  import CollapseBlock from './CollapseBlock.svelte'
  import RowActions from './RowActions.svelte'

  let { node, goToText, head: headOf, body }: { node: TreeNode; goToText: string; head: Snippet<[TreeNode]>; body: Snippet<[TreeNode]> } = $props()
</script>

{#each node.children as child (child.key)}
  <CollapseBlock node={child}>
    {#snippet head()}{@render headOf(child)}{/snippet}
    {#snippet actions()}
      <RowActions goTo={nodeTarget(child, goToText)}><RemoveNodeButton node={child} /></RowActions>
    {/snippet}
    {@render body(child)}
  </CollapseBlock>
{:else}
  <p class="hint">{TEXT.empty}</p>
{/each}
