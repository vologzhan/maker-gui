<script module lang="ts">
  export type RemoveDialog = { title: string; text: string; requireName?: string | null }
</script>

<script lang="ts">
  import { TEXT } from '../dictionary'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import RemoveButton from './RemoveButton.svelte'

  let { label, dialog, onremove }: { label: string; dialog: RemoveDialog; onremove: () => void } = $props()

  let confirming = $state(false)

  function confirm() {
    confirming = false
    onremove()
  }
</script>

<RemoveButton {label} onclick={() => (confirming = true)} />

{#if confirming}
  <ConfirmDialog
    title={dialog.title}
    text={dialog.text}
    requireName={dialog.requireName ?? null}
    confirmLabel={TEXT.delete}
    onconfirm={confirm}
    oncancel={() => (confirming = false)}
  />
{/if}
