<script lang="ts">
  import type { SelectGroup } from './selectGroup'

  let {
    value = $bindable(''),
    options = [],
    groups = [],
    optionLabel = (option: string) => option,
    placeholder = '',
    label,
    invalid = false,
    disabled = false,
    onchange,
  }: {
    value?: string
    options?: readonly string[]
    groups?: readonly SelectGroup[]
    optionLabel?: (option: string) => string
    placeholder?: string
    label?: string
    invalid?: boolean
    disabled?: boolean
    onchange?: (value: string) => void
  } = $props()

  const known = $derived(options.includes(value) || groups.some((group) => group.options.some((option) => option.value === value)))

  function change(next: string) {
    value = next
    onchange?.(next)
  }
</script>

<select aria-label={label} class:invalid {disabled} {value} onchange={(e) => change(e.currentTarget.value)}>
  {#if !known}
    <option {value} disabled hidden>{placeholder}</option>
  {/if}
  {#each options as option (option)}
    <option value={option}>{optionLabel(option)}</option>
  {/each}
  {#each groups as group (group.label)}
    <optgroup label={group.label}>
      {#each group.options as option (option.value)}
        <option value={option.value}>{option.label}</option>
      {/each}
    </optgroup>
  {/each}
</select>

<style>
  select {
    max-width: var(--field-max-width);
  }
  .invalid {
    background: var(--danger-bg);
    border-color: var(--danger);
  }
</style>
