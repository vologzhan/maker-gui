<script lang="ts">
  import Icon from './Icon.svelte'
  import type { IconDef, IconSize } from './icons'

  let {
    icon,
    label,
    variant,
    size = 'base',
    strokeWidth = 1.5,
    text,
    disabled = false,
    role,
    onclick,
  }: {
    icon: IconDef
    label: string
    variant: 'add' | 'muted' | 'danger' | 'neutral'
    size?: IconSize
    strokeWidth?: number
    text?: string
    disabled?: boolean
    role?: string
    onclick?: (event: MouseEvent) => void
  } = $props()
</script>

<button class="icon-button {variant}" {role} {disabled} {onclick} title={label} aria-label={label}>
  <Icon {icon} {size} {strokeWidth} />
  {#if text}<span class="text">{text}</span>{/if}
</button>

<style>
  .icon-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0.25rem;
    flex: none;
    padding: 0.125rem;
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
  .icon-button.muted {
    color: var(--muted);
  }
  .icon-button.muted:is(:hover, :focus-visible):not(:disabled) {
    color: var(--add);
  }
  .icon-button.danger {
    color: var(--danger);
  }
  .icon-button.neutral {
    color: var(--accent);
  }
  .text {
    font-size: var(--font-base);
  }
</style>
