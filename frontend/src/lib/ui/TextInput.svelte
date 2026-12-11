<script lang="ts">
  let {
    value = $bindable(''),
    label,
    placeholder = '',
    disabled = false,
    missing = false,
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
    missing?: boolean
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
  class:missing
  class:invalid
  {value}
  placeholder={placeholder || undefined}
  {disabled}
  style:width
  use:focus
  oninput={(e) => {
    value = e.currentTarget.value
    oninput?.(value)
  }}
  onblur={(e) => onblur?.(e.currentTarget.value)}
  {onkeydown}
  {onpointerdown}
/>

<style>
  input {
    max-width: var(--field-max-width);
  }
  .missing {
    background: var(--missing-bg);
    border-color: var(--warn);
  }
  .invalid {
    background: var(--invalid-bg);
    border-color: var(--danger);
  }
</style>
