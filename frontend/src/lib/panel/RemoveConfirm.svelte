<script lang="ts">
  import { deleteNode, reportSaveError } from '../actions'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import { removeDialog } from '../removeDialog'
  import { countRemoved, type TreeNode } from '../tree'

  /** Подтверждение удаления узла: общее для шапки вкладки, групп и endpoint (FAQ 8, 11, 19). */
  let { node, oncancel }: { node: TreeNode; oncancel: () => void } = $props()

  const dialog = $derived(removeDialog(node, countRemoved(node)))

  async function remove() {
    const victim = node
    oncancel()
    try {
      await deleteNode(victim)
    } catch (error) {
      reportSaveError(error)
    }
  }
</script>

<ConfirmDialog
  title={dialog.title}
  text={dialog.text}
  requireName={dialog.requireName}
  confirmLabel="Удалить"
  onconfirm={remove}
  {oncancel}
/>
