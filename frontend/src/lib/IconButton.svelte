<script lang="ts">
  import Icon from './Icon.svelte'
  import type { IconDef } from './icons'

  let {
    icon,
    label,
    variant,
    size = 16,
    strokeWidth = 1.5,
    text,
    onclick,
  }: {
    icon: IconDef
    /** Подпись для title и aria-label. Берётся снаружи: AddButton и RemoveButton берут её из labels.ts. */
    label: string
    /** Вид: добавление (зелёный) или удаление (красный). Обычной кнопки без вида нет. */
    variant: 'add' | 'danger'
    size?: number
    strokeWidth?: number
    /** Видимый текст рядом с иконкой (кнопка «Сервис» над деревом). */
    text?: string
    onclick?: (event: MouseEvent) => void
  } = $props()
</script>

<button class="icon-button {variant}" {onclick} title={label} aria-label={label}>
  <Icon {icon} {size} {strokeWidth} />
  {#if text}<span class="text">{text}</span>{/if}
</button>

<style>
  .icon-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 4px;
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
  .icon-button.add {
    color: var(--add);
  }
  .icon-button.danger {
    color: var(--danger);
  }
  .text {
    font-size: 14px;
  }
</style>
