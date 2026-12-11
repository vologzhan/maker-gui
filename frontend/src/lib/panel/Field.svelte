<script lang="ts">
  import { TEXT } from '../dictionary'
  import { untrack } from 'svelte'
  import { adoptIncoming, autosave, commitPolicy, type FieldKind } from '../autosave'
  import { reportSaveError } from '../actions'
  import Select from '../ui/Select.svelte'

  type Value = string | boolean

  let {
    label,
    kind = 'text',
    value,
    options = [],
    optionLabel = (option: string) => option,
    placeholder = '',
    missing = false,
    required = false,
    warning = '',
    disabled = false,
    hideLabel = false,
    oninput,
    onsave,
  }: {
    label: string
    kind?: FieldKind
    value: Value
    options?: string[]
    optionLabel?: (option: string) => string
    placeholder?: string
    missing?: boolean
    required?: boolean
    warning?: string
    disabled?: boolean
    hideLabel?: boolean
    oninput?: (value: string) => void
    onsave: (value: Value) => Promise<unknown>
  } = $props()

  let local = $state<Value>(untrack(() => value))
  let saved = $state<Value>(untrack(() => value))
  let error = $state<string | null>(null)

  $effect(() => {
    const adopted = adoptIncoming(untrack(() => saved), value)
    if (adopted) {
      local = adopted.value
      saved = adopted.value
      error = null
    }
  })

  const emptyRequired = $derived(required && (local as unknown) === '')
  const needsValue = $derived(missing || emptyRequired)

  async function commit(next: Value, event: 'blur' | 'change') {
    if (commitPolicy(kind) !== event) return
    local = next
    const outcome = await autosave(saved, next, onsave, reportSaveError, required)
    saved = outcome.saved
    error = outcome.error
  }
</script>

<label class="field" class:missing={needsValue} class:invalid={error !== null} class:warned={warning !== ''} class:checkbox={kind === 'checkbox'}>
  {#if !hideLabel}
    <span class="title">
      {label}
      {#if needsValue}<span class="required">{TEXT.notFilled}</span>{/if}
    </span>
  {/if}
  {#if kind === 'checkbox'}
    <input
      type="checkbox"
      aria-label={label}
      checked={local as boolean}
      {disabled}
      onchange={(e) => commit(e.currentTarget.checked, 'change')}
    />
  {:else if kind === 'select'}
    <Select {label} {options} {optionLabel} {disabled} missing={needsValue} value={local as string} onchange={(v) => commit(v, 'change')} />
  {:else}
    <input
      type="text"
      aria-label={label}
      value={local}
      placeholder={placeholder || undefined}
      {disabled}
      oninput={(e) => {
        local = e.currentTarget.value
        oninput?.(local)
      }}
      onblur={(e) => commit(e.currentTarget.value, 'blur')}
      onkeydown={(e) => {
        if (e.key === 'Enter') e.currentTarget.blur()
      }}
    />
  {/if}
  {#if hideLabel && emptyRequired}<span class="required">{TEXT.notFilled}</span>{/if}
  {#if error}<span class="error">{error}</span>{/if}
  {#if warning}<span class="warning">{warning}</span>{/if}
</label>

<style>
  .field {
    align-self: flex-start;
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin-bottom: var(--field-gap, 12px);
  }
  .title {
    color: var(--label);
  }
  .required {
    margin-left: 6px;
    font-size: var(--font-small);
    color: var(--warn);
  }
  input[type='text'] {
    max-width: var(--field-max-width);
  }
  .checkbox {
    flex-direction: row;
    align-items: center;
    justify-content: center;
    height: var(--control-height);
  }
  .checkbox input[type='checkbox'] {
    width: var(--checkbox-size);
    height: var(--checkbox-size);
    margin: 0;
  }
  .missing input[type='text'],
  .warned input[type='text'] {
    background: var(--missing-bg);
    border-color: var(--warn);
  }
  .invalid input[type='text'] {
    border-color: var(--danger);
    background: var(--invalid-bg);
  }
  .error {
    color: var(--danger);
  }
  .warning {
    font-size: var(--font-small);
    color: var(--warn);
  }
</style>
