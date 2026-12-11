<script lang="ts">
  import { TEXT } from '../dictionary'
  import { untrack } from 'svelte'
  import { adoptIncoming, autosave, commitPolicy, type FieldKind } from '../autosave'
  import { reportSaveError } from '../actions'
  import Checkbox from '../ui/Checkbox.svelte'
  import Select from '../ui/Select.svelte'
  import TextInput from '../ui/TextInput.svelte'
  import Message from '../ui/Message.svelte'
  import { issueNode, liveErrors, newFieldId } from '../issues.svelte'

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

  const issueKey = issueNode()
  const fieldId = newFieldId()

  const hasError = $derived(needsValue || error !== null)

  $effect(() => {
    if (issueKey === undefined) return
    const on = hasError
    untrack(() => liveErrors.set(issueKey, fieldId, on))
  })

  $effect(() => () => {
    if (issueKey !== undefined) liveErrors.set(issueKey, fieldId, false)
  })

  async function commit(next: Value, event: 'blur' | 'change') {
    if (commitPolicy(kind) !== event) return
    local = next
    const outcome = await autosave(saved, next, onsave, reportSaveError, required)
    saved = outcome.saved
    error = outcome.error
  }
</script>

<div class="field" class:invalid={needsValue || error !== null} class:warned={warning !== ''} class:checkbox={kind === 'checkbox'}>
  {#if !hideLabel}
    <span class="title">{label}</span>
  {/if}
  {#if kind === 'checkbox'}
    <Checkbox {label} checked={local as boolean} {disabled} onchange={(v) => commit(v, 'change')} />
  {:else if kind === 'select'}
    <Select {label} {options} {optionLabel} {disabled} invalid={needsValue || error !== null} value={local as string} onchange={(v) => commit(v, 'change')} />
  {:else}
    <TextInput
      {label}
      value={local as string}
      {placeholder}
      {disabled}
      invalid={needsValue || error !== null}
      warning={warning !== ''}
      oninput={(v) => {
        local = v
        oninput?.(v)
      }}
      onblur={(v) => commit(v, 'blur')}
      onkeydown={(e) => {
        if (e.key === 'Enter') e.currentTarget.blur()
      }}
    />
  {/if}
  {#if needsValue}<Message text={TEXT.notFilled} />{/if}
  {#if error}<Message text={error} />{/if}
  {#if warning}<Message warning text={warning} />{/if}
</div>

<style>
  .field {
    align-self: flex-start;
    display: flex;
    flex-direction: column;
    gap: var(--label-gap);
    margin-bottom: var(--field-gap, 12px);
  }
  .title {
    color: var(--label);
  }
  .checkbox {
    flex-direction: row;
    align-items: center;
    justify-content: center;
    height: var(--control-height);
  }
</style>
