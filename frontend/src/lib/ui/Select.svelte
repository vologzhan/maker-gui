<script lang="ts">
  import type { SelectGroup } from './selectGroup'

  let {
    value = $bindable(''),
    options = [],
    groups = [],
    optionLabel = (option: string) => option,
    label,
    invalid = false,
    disabled = false,
    onchange,
  }: {
    value?: string
    options?: readonly string[]
    groups?: readonly SelectGroup[]
    optionLabel?: (option: string) => string
    label?: string
    invalid?: boolean
    disabled?: boolean
    onchange?: (value: string) => void
  } = $props()

  const INDENT = '\u2002'

  const known = $derived(options.includes(value) || groups.some((group) => group.options.some((option) => option.value === value)))

  const title = $derived(groups.flatMap((group) => group.options).find((option) => option.value === value)?.label ?? (options.includes(value) ? optionLabel(value) : undefined))

  function change(next: string) {
    value = next
    onchange?.(next)
  }
</script>

<select aria-label={label} {title} class:invalid class:grouped={groups.length > 0} {disabled} {value} onchange={(e) => change(e.currentTarget.value)}>
  {#if !known}
    <option {value} disabled hidden></option>
  {/if}
  {#each options as option (option)}
    <option value={option}>{optionLabel(option)}</option>
  {/each}
  {#each groups as group (group.label)}
    <option value={`group:${group.label}`} disabled>{group.label}</option>
    {#each group.options as option (option.value)}
      <option value={option.value}>{INDENT + option.label}</option>
    {/each}
  {/each}
</select>

<style>
  select {
    max-width: var(--select-max-width, var(--field-max-width));
    text-overflow: ellipsis;
  }
  .grouped {
    padding-left: max(0px, 6px - 0.5em);
  }
  .invalid {
    background: var(--danger-bg);
    border-color: var(--danger);
  }
</style>
