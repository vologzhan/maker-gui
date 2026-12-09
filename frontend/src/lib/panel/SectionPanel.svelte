<script lang="ts">
  import type { TreeNode } from '../tree'
  import ChildList from './ChildList.svelte'
  import GroupList from './GroupList.svelte'

  let { node }: { node: TreeNode } = $props()

  /** Заголовок страницы раздела: у групп контроллеров — не имя узла дерева (FAQ 11). */
  const heading = $derived(node.kind === 'controllers' ? 'Группы контроллеров' : node.name)
</script>

<div class="section">
  <h2>{heading}</h2>
  {#if node.kind === 'controllers'}
    <GroupList {node} />
  {:else}
    <ChildList {node} />
  {/if}
</div>

<style>
  .section {
    font-size: 14px;
  }
</style>
