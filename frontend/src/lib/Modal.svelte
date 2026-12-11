<script lang="ts">
  import type { Snippet } from 'svelte'
  import { confirmKey } from './confirmKey'

  let {
    title,
    error = '',
    ready = true,
    confirmLabel,
    confirmVariant = 'primary',
    onconfirm,
    oncancel,
    children,
  }: {
    title: string
    /** Непустая строка — показывается в окне как ошибка. */
    error?: string
    /** Основная кнопка и Enter доступны только при ready. */
    ready?: boolean
    confirmLabel: string
    confirmVariant?: 'primary' | 'danger'
    onconfirm: () => void
    oncancel: () => void
    children?: Snippet
  } = $props()

  let dialog: HTMLDivElement

  /** Фокус на первом поле ввода окна при открытии. */
  function focusFirstField(node: HTMLElement) {
    node.querySelector('input')?.focus()
  }

  /** Escape — отмена, Enter — подтверждение, если оно доступно. */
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
  <div class="dialog" role="dialog" bind:this={dialog} use:focusFirstField aria-modal="true" aria-label={title}>
    <h3>{title}</h3>
    {@render children?.()}
    {#if error}
      <p class="error" role="alert">{error}</p>
    {/if}
    <div class="actions">
      <button onclick={oncancel}>Отмена</button>
      <button class={confirmVariant} disabled={!ready} onclick={onconfirm}>{confirmLabel}</button>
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
  .error {
    margin: 0 0 12px;
    color: var(--danger);
    font-size: var(--font-base);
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
  .primary {
    color: #fff;
    background: var(--accent);
    border: none;
    border-radius: 4px;
  }
  .danger {
    color: #fff;
    background: var(--danger);
    border: none;
    border-radius: 4px;
  }
  .primary:disabled,
  .danger:disabled {
    opacity: 0.4;
    cursor: default;
  }
</style>
