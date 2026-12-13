<script lang="ts">
  import { TEXT } from '../dictionary'
  import { untrack } from 'svelte'
  import { adoptIncoming, autosave, commitPolicy, type FieldKind } from '../autosave'
  import { reportSaveError } from '../actions'
  import Checkbox from '../ui/Checkbox.svelte'
  import Select from '../ui/Select.svelte'
  import type { SelectGroup } from '../ui/selectGroup'
  import TextInput from '../ui/TextInput.svelte'
  import Message from '../ui/Message.svelte'
  import { issueNode, liveErrors, newFieldId } from '../issues.svelte'
  import { messageText } from '../ui/fieldErrors'
  import { returningFocus } from '../focusTrap'

  type Value = string | boolean

  let {
    label,
    kind = 'text',
    value,
    options = [],
    groups = [],
    optionLabel = (option: string) => option,
    placeholder = '',
    message = '',
    warning = '',
    disabled = false,
    hideLabel = false,
    oninput,
    confirm,
    onsave,
  }: {
    label: string
    kind?: FieldKind
    value: Value
    options?: string[]
    groups?: SelectGroup[]
    optionLabel?: (option: string) => string
    placeholder?: string
    message?: string
    warning?: string
    disabled?: boolean
    hideLabel?: boolean
    oninput?: (value: string) => void
    confirm?: (next: Value) => Promise<boolean>
    onsave: (value: Value) => Promise<unknown>
  } = $props()

  let local = $state<Value>(untrack(() => value))
  let saved = $state<Value>(untrack(() => value))
  let error = $state<string | null>(null)
  let busy = $state(false)
  let root: HTMLDivElement

  $effect(() => {
    const adopted = adoptIncoming(untrack(() => saved), value)
    if (adopted) {
      local = adopted.value
      saved = adopted.value
      error = null
    }
  })

  const needsValue = $derived(message !== '')

  const issueKey = issueNode()
  const fieldId = newFieldId()

  const hasError = $derived(needsValue || error !== null)
  const warned = $derived(warning !== '' && !hasError)

  $effect(() => {
    if (issueKey === undefined) return
    const on = hasError
    untrack(() => liveErrors.set(issueKey, fieldId, on))
  })

  $effect(() => () => {
    if (issueKey !== undefined) liveErrors.set(issueKey, fieldId, false)
  })

  function commit(next: Value, event: 'blur' | 'change') {
    if (commitPolicy(kind) !== event || busy) return
    void returningFocus(root.querySelector<HTMLElement>('input, select'), () => save(next))
  }

  async function save(next: Value) {
    local = next
    if (confirm && next !== saved && !(await confirm(next))) {
      local = saved
      error = null
      return
    }
    busy = true
    try {
      const outcome = await autosave(saved, next, onsave, reportSaveError)
      saved = outcome.saved
      error = outcome.error
      if (outcome.cancelled) local = saved
    } finally {
      busy = false
    }
  }
</script>

<div class="field" bind:this={root} class:invalid={needsValue || error !== null} class:warned class:checkbox={kind === 'checkbox'}>
  {#if !hideLabel}
    <span class="title">{label}</span>
  {/if}
  {#if kind === 'checkbox'}
    <Checkbox {label} checked={local as boolean} disabled={disabled || busy} onchange={(v) => commit(v, 'change')} />
  {:else if kind === 'select'}
    <Select {label} {options} {groups} {optionLabel} disabled={disabled || busy} invalid={needsValue || error !== null} value={local as string} onchange={(v) => commit(v, 'change')} />
  {:else}
    <TextInput
      {label}
      value={local as string}
      {placeholder}
      disabled={disabled || busy}
      invalid={needsValue || error !== null}
      warning={warned}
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
  {#if needsValue}<Message text={messageText(message)} />{/if}
  {#if error}<Message text={error} />{/if}
  {#if warned}<Message warning text={warning} />{/if}
</div>

<style>
  .field {
    align-self: flex-start;
    display: flex;
    flex-direction: column;
    gap: var(--label-gap);
    margin-bottom: var(--field-gap, 0.75rem);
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
