<script lang="ts">
  let {
    text,
    label,
    title,
    disabled = false,
    onclick,
  }: {
    text: string
    label?: string
    title?: string
    disabled?: boolean
    onclick: () => void
  } = $props()
</script>

<button class="text-button" aria-label={label ?? text} {title} {disabled} {onclick}>{text}</button>

<style>
  .text-button {
    flex: none;
    font: inherit;
    font-size: var(--font-small);
    padding: 0.125rem 0.375rem;
    border: 1px solid var(--border);
    border-radius: 3px;
    background: var(--surface);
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
