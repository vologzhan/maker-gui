<script lang="ts">
  import Message from './ui/Message.svelte'
  import { TEXT } from './dictionary'
  import type { Snippet } from 'svelte'
  import { onMount } from 'svelte'
  import { confirmKey } from './confirmKey'
  import { focusOrigin, focusWhenEnabled, trapTab } from './focusTrap'

  let {
    title,
    error = '',
    ready = true,
    busy = false,
    wide = false,
    start = focusFirstInput,
    confirmLabel,
    confirmVariant = 'primary',
    onconfirm,
    oncancel,
    children,
  }: {
    title: string
    error?: string
    ready?: boolean
    busy?: boolean
    wide?: boolean
    start?: (dialog: HTMLElement) => void
    confirmLabel: string
    confirmVariant?: 'primary' | 'danger'
    onconfirm: () => void
    oncancel: () => void
    children?: Snippet
  } = $props()

  let dialog: HTMLDivElement

  function focusFirstInput(root: HTMLElement) {
    root.querySelector('input')?.focus()
  }

  onMount(() => {
    const returnTo = focusOrigin()
    start(dialog)

    return () => focusWhenEnabled(returnTo)
  })

  function onkeydown(event: KeyboardEvent) {
    if (event.key === 'Tab') {
      trapTab(dialog, event)
      return
    }
    const target = event.target
    const onButton = target instanceof HTMLButtonElement && dialog.contains(target)
    const action = confirmKey(event.key, ready, onButton, event.isComposing, busy, event.repeat)
    if (event.key === 'Enter' && (!onButton || event.repeat)) event.preventDefault()
    if (action === 'confirm') onconfirm()
    else if (action === 'cancel') oncancel()
  }
</script>

<svelte:window onkeydown={onkeydown} />

<div class="backdrop" role="presentation">
  <div class="dialog" class:wide role="dialog" bind:this={dialog} aria-modal="true" aria-label={title}>
    <h3>{title}</h3>
    {@render children?.()}
    {#if error}
      <div class="error"><Message text={error} /></div>
    {/if}
    <div class="actions">
      <button disabled={busy} onclick={oncancel}>{TEXT.cancel}</button>
      <button class={confirmVariant} disabled={!ready || busy} onclick={onconfirm}>{confirmLabel}</button>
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
    background: var(--backdrop);
  }
  .dialog {
    font-size: var(--font-base);
    box-sizing: border-box;
    width: min(var(--dialog-width), calc(100vw - 2rem));
    max-height: calc(100vh - 2rem);
    overflow-y: auto;
    overflow-wrap: anywhere;
    padding: 1rem;
    background: var(--surface);
    border-radius: 6px;
    box-shadow: var(--shadow-dialog);
  }
  .dialog.wide {
    width: min(var(--dialog-width-wide), calc(100vw - 2rem));
  }
  h3 {
    margin: 0 0 0.5rem;
  }
  .error {
    margin: 0 0 0.75rem;
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.5rem;
  }
  .actions button {
    font: inherit;
    padding: 0.25rem 0.75rem;
    cursor: pointer;
  }
  .primary {
    color: var(--on-fill);
    background: var(--accent);
    border: none;
    border-radius: 4px;
  }
  .danger {
    color: var(--on-fill);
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
