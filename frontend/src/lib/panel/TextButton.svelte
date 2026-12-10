<script lang="ts">
  /**
   * Маленькая текстовая кнопка в строке таблицы: «auto» у Default, «enable»/«disable» у PK связки.
   * label — aria-label (по умолчанию — text), title — подсказка при наведении.
   */
  let {
    text,
    label,
    title,
    disabled = false,
    onclick,
  }: { text: string; label?: string; title?: string; disabled?: boolean; onclick: () => void } = $props()
</script>

<button class="text-button" aria-label={label ?? text} {title} {disabled} {onclick}>{text}</button>

<style>
  .text-button {
    flex: none;
    font: inherit;
    font-size: 12px;
    padding: 2px 6px;
    border: 1px solid var(--border);
    border-radius: 3px;
    background: #fff;
    color: var(--accent);
    cursor: pointer;
  }
  .text-button:hover:not(:disabled) {
    background: var(--badge);
  }
  .text-button:disabled {
    color: var(--muted);
    opacity: 0.5;
    cursor: default;
  }
</style>
