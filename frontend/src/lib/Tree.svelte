<script lang="ts">
  import { treeStore } from './state.svelte'
  import { navigate, visibleNodes, type NavKey } from './keys'
  import { menuItems, renameNode, deleteNode, runCreate, serviceMenuItems, type MenuItem } from './actions'
  import { countRemoved, type TreeNode } from './tree'
  import TreeNodeRow from './TreeNode.svelte'
  import ContextMenu from './ContextMenu.svelte'
  import ConfirmDialog from './ConfirmDialog.svelte'
  import { hasNameEdit } from './names'
  import { applyMigration } from './migration'

  type Menu = { x: number; y: number; items: MenuItem[] }
  type Confirm = { node: TreeNode; count: number }

  let menu = $state<Menu | null>(null)
  let renamingKey = $state<string | null>(null)
  let confirm = $state<Confirm | null>(null)

  const isExpanded = (n: TreeNode) => treeStore.isExpanded(n)
  const visible = $derived(visibleNodes(treeStore.roots, isExpanded))

  const depthOf = (n: TreeNode) => n.path.length - 1

  function apply(key: NavKey) {
    const action = navigate(treeStore.roots, treeStore.selected, key, isExpanded)
    if (!action) return
    if (action.type === 'select') treeStore.select(action.node)
    else treeStore.toggle(action.node)
  }

  function askDelete(node: TreeNode) {
    confirm = { node, count: countRemoved(node) }
  }

  function startRename(node: TreeNode) {
    renamingKey = node.key
  }

  function pick(item: MenuItem) {
    menu = null
    if (item.op === 'rename') startRename(item.node)
    else if (item.op === 'delete') askDelete(item.node)
    else if (item.op === 'create' || item.op === 'createService') void runCreate(item)
    else if (item.op === 'migrate') void applyMigration(item.node, true)
  }

  function openMenu(node: TreeNode, event: MouseEvent) {
    const items = menuItems(node)
    menu = items.length > 0 ? { x: event.clientX, y: event.clientY, items } : null
  }

  /** «+ Сервис»: список шаблонов под кнопкой, даже если шаблон один (FAQ 3). */
  function openServiceMenu(event: MouseEvent) {
    const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
    const items = serviceMenuItems(treeStore.templates)
    menu = items.length > 0 ? { x: rect.left, y: rect.bottom, items } : null
  }

  function onkeydown(event: KeyboardEvent) {
    // пока идёт переименование, клавиши относятся к полю ввода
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
    if (!hasNameEdit(node.data?.default_name ?? false, name)) return
    void renameNode(node, name)
  }

  function commitDelete() {
    if (!confirm) return
    const node = confirm.node
    confirm = null
    void deleteNode(node)
  }
</script>

<div class="tree-wrap">
<div class="toolbar">
  <button onclick={openServiceMenu}>+ Сервис</button>
</div>
<div
  class="tree"
  role="tree"
  tabindex="0"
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
      oncontext={(n, e) => {
        treeStore.select(n)
        openMenu(n, e)
      }}
      onrename={commitRename}
      oncancelrename={() => (renamingKey = null)}
    />
  {/each}
</div>
</div>

{#if menu}
  <ContextMenu x={menu.x} y={menu.y} items={menu.items} onpick={pick} onclose={() => (menu = null)} />
{/if}

{#if confirm}
  {@const target = confirm.node}
  <ConfirmDialog
    title={`Удалить «${target.name}»?`}
    text={confirm.count > 0 ? `Вместе с ним будет удалено элементов: ${confirm.count}.` : 'Элемент будет удалён.'}
    requireName={target.kind === 'service' ? target.name : null}
    confirmLabel="Удалить"
    onconfirm={commitDelete}
    oncancel={() => (confirm = null)}
  />
{/if}

<style>
  .toolbar {
    padding: 8px 8px 0;
  }
  .tree {
    padding: 8px 4px;
    outline: none;
    font-size: 14px;
  }
  .tree:focus-visible {
    box-shadow: inset 0 0 0 1px var(--accent, #4a7bd0);
  }
</style>
