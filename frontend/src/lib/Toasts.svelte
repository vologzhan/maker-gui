<script lang="ts">
  import { dismiss, toasts } from './notify.svelte'
</script>

<div class="toasts" aria-live="polite">
  {#each toasts as toast (toast.id)}
    <button class="toast {toast.kind}" onclick={() => dismiss(toast.id)} title="Закрыть">{toast.text}</button>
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
    max-width: 420px;
    z-index: 10;
  }
  .toast {
    text-align: left;
    padding: 10px 14px;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: var(--bg-panel);
    color: var(--fg);
    font: inherit;
    cursor: pointer;
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.4);
  }
  .toast.error {
    border-color: var(--error);
  }
  .toast.ok {
    border-color: var(--ok);
  }
</style>
