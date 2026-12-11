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
    disabled = false,
    onclick,
  }: {
    icon: IconDef
    /** Подпись для title и aria-label. Берётся снаружи: AddButton и RemoveButton берут её из labels.ts. */
    label: string
    /** Вид: добавление (зелёный), удаление (красный) или переход (синий). */
    variant: 'add' | 'danger' | 'neutral'
    size?: number
    strokeWidth?: number
    /** Видимый текст рядом с иконкой (кнопка «Сервис» над деревом). */
    text?: string
    /** Неактивна: видна, но не нажимается; подсказка — label. */
    disabled?: boolean
    onclick?: (event: MouseEvent) => void
  } = $props()
</script>

<button class="icon-button {variant}" {disabled} {onclick} title={label} aria-label={label}>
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
  .icon-button:hover:not(:disabled) {
    background: var(--badge);
  }
  .icon-button:disabled {
    opacity: 0.4;
    cursor: default;
  }
  .icon-button.add {
    color: var(--add);
  }
  .icon-button.danger {
    color: var(--danger);
  }
  .icon-button.neutral {
    color: var(--accent);
  }
  .text {
    font-size: var(--font-large);
  }
</style>
