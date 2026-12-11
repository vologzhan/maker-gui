<script lang="ts">
  /**
   * Маленькая текстовая кнопка в строке таблицы: «auto» у Default, «enable»/«disable» у PK связки.
   * label — aria-label (по умолчанию — text), title — подсказка при наведении.
   * tone — вид: accent (рамка, синий текст), danger и add — цветная заливка с белым текстом.
   */
  let {
    text,
    label,
    title,
    tone = 'accent',
    disabled = false,
    onclick,
  }: {
    text: string
    label?: string
    title?: string
    tone?: 'accent' | 'danger' | 'add'
    disabled?: boolean
    onclick: () => void
  } = $props()
</script>

<button class="text-button {tone}" aria-label={label ?? text} {title} {disabled} {onclick}>{text}</button>

<style>
  .text-button {
    flex: none;
    font: inherit;
    font-size: var(--font-small);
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
  .text-button.danger,
  .text-button.add {
    color: #fff;
    background: var(--danger);
    border-color: transparent;
  }
  .text-button.add {
    background: var(--add);
  }
  .text-button.danger:disabled,
  .text-button.add:disabled {
    color: #fff;
  }
</style>
