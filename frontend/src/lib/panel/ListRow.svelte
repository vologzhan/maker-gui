<script lang="ts">
  import type { Snippet } from 'svelte'
  import { treeStore } from '../state.svelte'
  import { hashFromPath, type TreeNode } from '../tree'
  import { rowClickOpens } from './rowClick'

  let {
    node,
    name,
    cells,
    actions,
  }: {
    node: TreeNode
    name?: Snippet
    cells?: Snippet
    actions?: Snippet
  } = $props()

  let actionsCell: HTMLDivElement | undefined = $state()

  function onrowclick(event: MouseEvent) {
    const inActions = actionsCell?.contains(event.target as Node) ?? false
    if (!inActions) event.preventDefault()
    const click = { inActions, keyboard: event.detail === 0, selectedText: window.getSelection()?.toString() ?? '' }
    if (!rowClickOpens(click)) return
    treeStore.select(node)
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<li class="list-row" onclick={onrowclick}>
  {#if name}
    <div class="cell name">{@render name()}</div>
  {:else}
    <a class="link cell name" href={hashFromPath(node.path)} draggable="false">{node.name}</a>
  {/if}
  {@render cells?.()}
  <div class="cell actions" bind:this={actionsCell}>
    {@render actions?.()}
  </div>
</li>

<style>
  .list-row {
    position: relative;
    grid-column: 1 / -1;
    display: grid;
    grid-template-columns: subgrid;
    align-items: center;
    padding: 0.125rem 0.25rem;
    margin: 0 -0.25rem;
    border-radius: 4px;
    cursor: pointer;
  }
  .list-row:hover {
    background: var(--badge);
  }
  .name {
    min-width: 0;
    overflow-wrap: anywhere;
    justify-self: start;
    text-decoration: none;
    user-select: text;
  }
  .actions {
    position: relative;
    grid-column: -2;
    display: flex;
    align-items: center;
    gap: 0.25rem;
    cursor: default;
  }
</style>
