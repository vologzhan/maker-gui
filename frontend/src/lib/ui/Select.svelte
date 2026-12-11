<script lang="ts">
  let {
    value = $bindable(''),
    options,
    optionLabel = (option: string) => option,
    placeholder = '',
    label,
    missing = false,
    disabled = false,
    onchange,
  }: {
    value?: string
    options: readonly string[]
    optionLabel?: (option: string) => string
    placeholder?: string
    label?: string
    missing?: boolean
    disabled?: boolean
    onchange?: (value: string) => void
  } = $props()

  function change(next: string) {
    value = next
    onchange?.(next)
  }
</script>

<select aria-label={label} class:missing {disabled} {value} onchange={(e) => change(e.currentTarget.value)}>
  {#if !options.includes(value)}
    <option {value} disabled hidden>{placeholder}</option>
  {/if}
  {#each options as option (option)}
    <option value={option}>{optionLabel(option)}</option>
  {/each}
</select>

<style>
  select {
    max-width: var(--field-max-width);
  }
  .missing {
    background: var(--missing-bg);
    border-color: var(--warn);
  }
</style>
