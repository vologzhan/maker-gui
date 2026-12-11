<script lang="ts">
  import { dismiss, toasts } from './toasts.svelte'
  import { icons } from './icons'
  import Icon from './Icon.svelte'
</script>

<div class="toasts" aria-live="polite">
  {#each toasts as toast (toast.id)}
    <div class="toast" role="alert">
      <span>{toast.text}</span>
      <button aria-label="Закрыть" onclick={() => dismiss(toast.id)}>
        <Icon icon={icons.close} size={12} />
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
    max-width: 380px;
    padding: 8px 10px;
    border-radius: 4px;
    background: #7a1f1f;
    color: #fff;
    font-size: var(--font-base);
  }
  .toast button {
    border: none;
    background: none;
    color: inherit;
    cursor: pointer;
    padding: 0;
  }
</style>
