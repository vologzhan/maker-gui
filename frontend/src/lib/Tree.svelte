<script lang="ts">
  import { treeStore } from './state.svelte'
  import { navigate, visibleNodes, type NavKey } from './keys'
  import { renameNode, removeNode, runAction, type MenuItem } from './actions'
  import { menuGroups, menuItems } from './nodeActions'
  import type { TreeNode } from './tree'
  import { hasRenameValue } from './names'
  import TreeNodeRow from './TreeNode.svelte'
  import ContextMenu from './ContextMenu.svelte'
  import { untrack } from 'svelte'
  import { returningFocus } from './focusTrap'
  import type { TreeService } from '../api/response/tree'
  import { composeStore } from './compose.svelte'

  type Menu = { x: number; y: number; row: TreeNode }

  let menu = $state<Menu | null>(null)
  let renamingKey = $state<string | null>(null)

  const isExpanded = (n: TreeNode) => treeStore.isExpanded(n)
  const visible = $derived(visibleNodes(treeStore.roots, isExpanded))

  const depthOf = (n: TreeNode) => {
    let depth = 0
    for (let p = n.parent; p; p = p.parent) depth++
    return depth
  }

  $effect(() => {
    const ids = (treeStore.roots[0]?.children ?? []).filter((s) => (s.data as TreeService).has_docker).map((s) => s.id)
    untrack(() => ids.forEach((id) => composeStore.ensure(id)))
  })

  let treeEl = $state<HTMLElement | null>(null)

  $effect(() => {
    const key = treeStore.selected?.key
    const tree = treeEl
    if (!key || !tree) return
    const active = document.activeElement
    if (!(active instanceof HTMLElement) || !tree.contains(active)) return
    const owner = active.closest<HTMLElement>('[role=treeitem]')
    if (!owner || owner.dataset.key === key) return
    rowOf(key)?.focus()
  })

  function apply(key: NavKey) {
    const action = navigate(treeStore.roots, treeStore.selected, key, isExpanded)
    if (!action) return
    if (action.type === 'select') treeStore.select(action.node)
    else treeStore.toggle(action.node)
  }

  function rowOf(key: string): HTMLElement | null {
    return treeEl?.querySelector<HTMLElement>(`[role=treeitem][data-key="${CSS.escape(key)}"]`) ?? null
  }

  function askDelete(node: TreeNode) {
    void returningFocus(rowOf(node.key), () => removeNode(node))
  }

  function startRename(node: TreeNode) {
    renamingKey = node.key
  }

  function pick(item: MenuItem) {
    menu = null
    if (item.op === 'rename') startRename(item.node)
    else if (item.op === 'delete') askDelete(item.node)
    else {
      if (item.op === 'run' && item.page && treeStore.selected?.key !== item.page.key) treeStore.select(item.page)
      void runAction(item)
    }
  }

  function openMenu(node: TreeNode, event: MouseEvent) {
    menu = { x: event.clientX, y: event.clientY, row: node }
  }

  function onkeydown(event: KeyboardEvent) {
    if (renamingKey !== null) return
    const keys: string[] = ['ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight']
    if (keys.includes(event.key)) {
      event.preventDefault()
      apply(event.key as NavKey)
      return
    }
    const selected = treeStore.selected
    if (!selected) return
    const items = menuItems(selected)
    if (event.key === 'F2' && items.some((i) => i.op === 'rename')) {
      event.preventDefault()
      startRename(selected)
    } else if (event.key === 'Delete' && items.some((i) => i.op === 'delete')) {
      event.preventDefault()
      askDelete(selected)
    }
  }

  function commitRename(node: TreeNode, name: string) {
    renamingKey = null
    if (!hasRenameValue(name)) return
    void returningFocus(rowOf(node.key), () => renameNode(node, name))
  }

</script>

<div class="tree-wrap">
<div
  class="tree"
  role="tree"
  tabindex="0"
  bind:this={treeEl}
  {onkeydown}
  oncontextmenu={(e) => e.preventDefault()}
>
  {#each visible as node (node.key)}
    <TreeNodeRow
      {node}
      depth={depthOf(node)}
      expanded={treeStore.isExpanded(node)}
      selected={treeStore.selected?.key === node.key}
      renaming={renamingKey === node.key}
      onselect={(n) => treeStore.select(n)}
      ontoggle={(n) => treeStore.toggle(n)}
      menuOpen={menu?.row.key === node.key}
      oncontext={(n, e) => openMenu(n, e)}
      onrename={commitRename}
      oncancelrename={() => (renamingKey = null)}
    />
  {/each}
</div>
</div>

{#if menu}
  <ContextMenu x={menu.x} y={menu.y} groups={menuGroups(menu.row)} onpick={pick} onclose={() => (menu = null)} />
{/if}

<style>
  .tree {
    padding: 0.5rem 0.25rem;
    outline: none;
    font-size: var(--font-large);
  }
  .tree:focus-visible {
    box-shadow: inset 0 0 0 1px var(--accent);
  }
</style>
