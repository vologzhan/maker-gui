<script lang="ts">
  import { windowLostFocus } from '../focusTrap'

  let {
    value = $bindable(''),
    label,
    placeholder = '',
    disabled = false,
    warning = false,
    invalid = false,
    autofocus = false,
    width,
    oninput,
    onblur,
    onkeydown,
    onpointerdown,
  }: {
    value?: string
    label?: string
    placeholder?: string
    disabled?: boolean
    warning?: boolean
    invalid?: boolean
    autofocus?: boolean
    width?: string
    oninput?: (value: string) => void
    onblur?: (value: string) => void
    onkeydown?: (event: KeyboardEvent & { currentTarget: HTMLInputElement }) => void
    onpointerdown?: (event: PointerEvent) => void
  } = $props()

  function focus(node: HTMLInputElement) {
    if (!autofocus) return
    node.focus()
    node.select()
  }
</script>

<input
  type="text"
  aria-label={label}
  class:warning
  class:invalid
  {value}
  placeholder={placeholder || undefined}
  {disabled}
  title={disabled && value !== '' ? value : undefined}
  style:width
  use:focus
  oninput={(e) => {
    value = e.currentTarget.value
    oninput?.(value)
  }}
  onblur={(e) => {
    if (!windowLostFocus(e.currentTarget)) onblur?.(e.currentTarget.value)
  }}
  {onkeydown}
  {onpointerdown}
/>

<style>
  input {
    max-width: var(--field-max-width);
  }
  input:disabled {
    text-overflow: ellipsis;
  }
  .invalid {
    background: var(--danger-bg);
    border-color: var(--danger);
  }
  .warning {
    background: var(--warn-bg);
    border-color: var(--warn);
  }
</style>
