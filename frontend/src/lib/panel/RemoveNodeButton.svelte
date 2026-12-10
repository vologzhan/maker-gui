<script lang="ts">
  import { deleteNode, reportSaveError } from '../actions'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import RemoveButton from '../RemoveButton.svelte'
  import type { ItemKind } from '../labels'
  import { removeDialog } from '../removeDialog'
  import { countRemoved, type NodeKind, type TreeNode } from '../tree'

  /**
   * Корзина узла с подтверждением: общая для шапки страницы, списков и главной (TASK 13).
   * Вид для подписи выводится из node.kind; узел без меню (фиксированный сервис maker) — ничего не рисует.
   */
  let { node }: { node: TreeNode } = $props()

  /** Разделы «Контроллеры» и «Таблицы» виртуальные: для них корзины нет. */
  function itemKindOf(kind: NodeKind): ItemKind | null {
    return kind === 'entities' || kind === 'controllers' ? null : kind
  }

  const kind = $derived(itemKindOf(node.kind))
  const dialog = $derived(removeDialog(node, countRemoved(node)))
  let confirming = $state(false)

  async function remove() {
    const victim = node
    confirming = false
    try {
      await deleteNode(victim)
    } catch (error) {
      reportSaveError(error)
    }
  }
</script>

{#if kind && node.menu !== 'none'}
  <RemoveButton {kind} onclick={() => (confirming = true)} />
{/if}

{#if confirming}
  <ConfirmDialog
    title={dialog.title}
    text={dialog.text}
    requireName={dialog.requireName}
    confirmLabel="Удалить"
    onconfirm={remove}
    oncancel={() => (confirming = false)}
  />
{/if}
