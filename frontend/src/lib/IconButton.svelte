<script lang="ts">
  import Icon from './Icon.svelte'
  import type { IconDef } from './icons'

  let {
    icon,
    label,
    danger = false,
    size = 16,
    onclick,
  }: {
    icon: IconDef
    /** Подпись для title и aria-label: текст прежней кнопки (FAQ 8, 13). */
    label: string
    /** Опасное действие: красная иконка (FAQ 8). */
    danger?: boolean
    size?: number
    onclick?: (event: MouseEvent) => void
  } = $props()
</script>

<button class="icon-button" class:danger {onclick} title={label} aria-label={label}>
  <Icon {icon} {size} />
</button>

<style>
  .icon-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    padding: 2px;
    border: none;
    border-radius: 3px;
    background: none;
    color: inherit;
    cursor: pointer;
  }
  .icon-button:hover {
    background: var(--badge);
  }
  .icon-button.danger {
    color: var(--danger);
  }
</style>
