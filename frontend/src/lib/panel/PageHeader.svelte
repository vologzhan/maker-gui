<script lang="ts">
  import type { Snippet } from 'svelte'
  import { TEXT } from '../dictionary'
  import type { TreeNode } from '../tree'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import SectionHeader from './SectionHeader.svelte'

  let {
    node,
    meta,
    extra,
  }: {
    node: TreeNode
    meta?: Snippet
    extra?: Snippet
  } = $props()
</script>

<div class="page-header">
  <SectionHeader heading={node.name || TEXT.noName} {meta}>
    {#snippet actions()}
      {#if extra}{@render extra()}{/if}
      <RemoveNodeButton {node} />
    {/snippet}
  </SectionHeader>
</div>
