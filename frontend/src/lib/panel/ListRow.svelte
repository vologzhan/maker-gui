<script lang="ts">
  import type { Snippet } from 'svelte'
  import { treeStore } from '../state.svelte'
  import { hashFromPath, type TreeNode } from '../tree'
  import { isRemoveTarget } from '../removeHover'
  import { rowClickOpens } from './rowClick'

  let {
    node,
    nested = false,
    removing = false,
    onremovehover,
    onopen,
    cells,
    actions,
  }: {
    node: TreeNode
    nested?: boolean
    removing?: boolean
    onremovehover?: (on: boolean) => void
    onopen?: () => void
    cells?: Snippet
    actions?: Snippet
  } = $props()

  let actionsCell: HTMLDivElement | undefined = $state()

  function onrowclick(event: MouseEvent) {
    const inActions = actionsCell?.contains(event.target as Node) ?? false
    if (!inActions) event.preventDefault()
    const click = { inActions, keyboard: event.detail === 0, selectedText: window.getSelection()?.toString() ?? '' }
    if (!rowClickOpens(click)) return
    if (onopen) onopen()
    else treeStore.select(node)
  }
</script>

<!--
  svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions
  Клик по всей строке — только мышь (FAQ 9, 18); с клавиатуры строка открывается ссылкой имени, семантика списка li сохраняется.
-->
<li class="list-row" class:removing onclick={onrowclick}>
  <a class="link cell name" class:nested href={hashFromPath(node.path)} draggable="false">{node.name}</a>
  {@render cells?.()}
  <!-- svelte-ignore a11y_no_static_element_interactions — наведение только подсвечивает строку, действий нет -->
  <div
    class="cell actions"
    bind:this={actionsCell}
    onpointerover={(e) => isRemoveTarget(e.target) && onremovehover?.(true)}
    onpointerout={(e) => isRemoveTarget(e.target) && onremovehover?.(false)}
  >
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
    padding: 2px 4px;
    margin: 0 -4px;
    border-radius: 4px;
    cursor: pointer;
  }
  .list-row:hover {
    background: var(--badge);
  }
  .name {
    justify-self: start;
    text-decoration: none;
    user-select: text;
  }
  .nested {
    margin-left: 18px;
  }
  .actions {
    position: relative;
    grid-column: -2;
    display: flex;
    align-items: center;
    gap: 4px;
    cursor: default;
  }
</style>
