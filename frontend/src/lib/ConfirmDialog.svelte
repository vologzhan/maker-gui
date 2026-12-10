<script lang="ts">
  import { confirmKey } from './confirmKey'

  let {
    title,
    text,
    requireName = null,
    confirmLabel,
    onconfirm,
    oncancel,
  }: {
    title: string
    text: string
    /** Если задано — подтверждение только после ввода этого имени (FAQ 20). */
    requireName?: string | null
    confirmLabel: string
    onconfirm: () => void
    oncancel: () => void
  } = $props()

  let typed = $state('')
  const ready = $derived(requireName === null || typed === requireName)

  function focusOnMount(node: HTMLInputElement) {
    node.focus()
  }

  let dialog: HTMLDivElement

  /** Escape — отмена, Enter — подтверждение (удаление), если оно доступно. */
  function onkeydown(event: KeyboardEvent) {
    const target = event.target
    const onButton = target instanceof HTMLButtonElement && dialog.contains(target)
    const action = confirmKey(event.key, ready, onButton, event.isComposing)
    // Enter не уходит дальше: кнопка вне окна (корзина) не нажимается повторно
    if (event.key === 'Enter' && !onButton) event.preventDefault()
    if (action === 'confirm') onconfirm()
    else if (action === 'cancel') oncancel()
  }
</script>

<svelte:window onkeydown={onkeydown} />

<div class="backdrop" role="presentation">
  <div class="dialog" role="dialog" bind:this={dialog} aria-modal="true" aria-label={title}>
    <h3>{title}</h3>
    <p>{text}</p>
    {#if requireName !== null}
      <label>
        Введите «{requireName}» для подтверждения
        <input bind:value={typed} use:focusOnMount />
      </label>
    {/if}
    <div class="actions">
      <button onclick={oncancel}>Отмена</button>
      <button class="danger" disabled={!ready} onclick={onconfirm}>{confirmLabel}</button>
    </div>
  </div>
</div>

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    z-index: 30;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgb(0 0 0 / 0.25);
  }
  .dialog {
    width: 380px;
    padding: 16px;
    background: #fff;
    border-radius: 6px;
    box-shadow: 0 8px 24px rgb(0 0 0 / 0.2);
  }
  h3 {
    margin: 0 0 8px;
  }
  p {
    margin: 0 0 12px;
  }
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin-bottom: 12px;
    font-size: 13px;
  }
  input {
    font: inherit;
    padding: 4px 6px;
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
  .actions button {
    font: inherit;
    padding: 4px 12px;
    cursor: pointer;
  }
  .danger {
    color: #fff;
    background: var(--danger);
    border: none;
    border-radius: 4px;
  }
  .danger:disabled {
    opacity: 0.4;
    cursor: default;
  }
</style>
