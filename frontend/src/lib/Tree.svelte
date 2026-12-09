<script lang="ts">
  import { treeStore } from './state.svelte'
  import { navigate, visibleNodes, type NavKey } from './keys'
  import { menuItems, renameNode, deleteNode, runCreate, saveForm, reportSaveError, serviceMenuItems, type MenuItem } from './actions'
  import { service } from '../api/controller/service'
  import AddButton from './AddButton.svelte'
  import { countRemoved, type TreeNode } from './tree'
  import TreeNodeRow from './TreeNode.svelte'
  import ContextMenu from './ContextMenu.svelte'
  import ConfirmDialog from './ConfirmDialog.svelte'
  import { removeDialog } from './removeDialog'
  import { hasNameEdit } from './names'
  import { applyMigration } from './migration'

  /** row — строка, к которой относится меню; у меню «+ Сервис» строки нет (null). */
  type Menu = { x: number; y: number; items: MenuItem[]; row: TreeNode | null }
  type Confirm = { node: TreeNode; count: number }

  let menu = $state<Menu | null>(null)
  let renamingKey = $state<string | null>(null)
  let confirm = $state<Confirm | null>(null)

  const isExpanded = (n: TreeNode) => treeStore.isExpanded(n)
  const visible = $derived(visibleNodes(treeStore.roots, isExpanded))

  const depthOf = (n: TreeNode) => n.path.length - 1

  let treeEl = $state<HTMLElement | null>(null)

  /**
   * Выбор поменялся без клика по кнопке узла (переход по адресу, меню): фокус, оставшийся на кнопке
   * другого узла, переносим на выбранный — рамка стоит на выбранном узле (FAQ 22).
   */
  $effect(() => {
    const key = treeStore.selected?.key
    const tree = treeEl
    if (!key || !tree) return
    const active = document.activeElement
    if (!(active instanceof HTMLElement) || !tree.contains(active)) return
    const owner = active.closest<HTMLElement>('[role=treeitem]')
    if (!owner || owner.dataset.key === key) return
    tree.querySelector<HTMLElement>(`[role=treeitem][data-key="${CSS.escape(key)}"]`)?.focus()
  })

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
    menu = items.length > 0 ? { x: event.clientX, y: event.clientY, items, row: node } : null
  }

  function reloadFromDisk() {
    saveForm(() => service.reload({})).catch(reportSaveError)
  }

  /** «+ Сервис»: список шаблонов под кнопкой, даже если шаблон один (FAQ 3). */
  function openServiceMenu(event: MouseEvent) {
    const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
    const items = serviceMenuItems(treeStore.templates)
    menu = items.length > 0 ? { x: rect.left, y: rect.bottom, items, row: null } : null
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
  <AddButton kind="service" text="Сервис" onclick={openServiceMenu} />
  <button onclick={reloadFromDisk}>↻ Перечитать с диска</button>
</div>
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
      menuOpen={menu?.row?.key === node.key}
      oncontext={(n, e) => openMenu(n, e)}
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
  {@const dlg = removeDialog(confirm.node, confirm.count)}
  <ConfirmDialog
    title={dlg.title}
    text={dlg.text}
    requireName={dlg.requireName}
    confirmLabel="Удалить"
    onconfirm={commitDelete}
    oncancel={() => (confirm = null)}
  />
{/if}

<style>
  .toolbar {
    display: flex;
    align-items: center;
    gap: 8px;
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
