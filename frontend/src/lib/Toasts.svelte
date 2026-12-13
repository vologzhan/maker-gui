<script lang="ts">
  import { TEXT } from './dictionary'
  import { dismiss, toasts } from './toasts.svelte'
  import { icons } from './icons'
  import Icon from './Icon.svelte'
</script>

<div class="toasts" aria-live="polite">
  {#each toasts as toast (toast.id)}
    <div class="toast" class:error={toast.error} role={toast.error ? 'alert' : 'status'}>
      <span>{toast.text}</span>
      <button aria-label={TEXT.close} onclick={() => dismiss(toast.id)}>
        <Icon icon={icons.close} size="small" />
      </button>
    </div>
  {/each}
</div>

<style>
  .toasts {
    position: fixed;
    right: 1rem;
    bottom: 1rem;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    z-index: 10;
  }
  .toast {
    display: flex;
    align-items: flex-start;
    gap: 0.5rem;
    max-width: min(var(--dialog-width), calc(100vw - 2rem));
    overflow-wrap: anywhere;
    padding: 0.5rem 0.625rem;
    border-radius: 4px;
    background: var(--ok);
    color: var(--on-fill);
  }
  .toast.error {
    background: var(--danger);
  }
  .toast button {
    border: none;
    background: none;
    color: inherit;
    cursor: pointer;
    padding: 0;
  }
</style>
