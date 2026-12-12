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
    right: 16px;
    bottom: 16px;
    display: flex;
    flex-direction: column;
    gap: 8px;
    z-index: 10;
  }
  .toast {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    max-width: var(--dialog-width);
    padding: 8px 10px;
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
