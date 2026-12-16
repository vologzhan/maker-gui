<script lang="ts">
  import { untrack } from 'svelte'
  import { commitPolicy, type FieldKind } from '../autosave'
  import { FieldSave } from '../fieldSave.svelte'
  import Checkbox from '../ui/Checkbox.svelte'
  import Select from '../ui/Select.svelte'
  import type { SelectGroup } from '../ui/selectGroup'
  import TextInput from '../ui/TextInput.svelte'
  import Message from '../ui/Message.svelte'
  import ReviewButton from '../ui/ReviewButton.svelte'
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
    check,
    review = false,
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
    check?: (text: string) => string | null
    review?: boolean
    onsave: (value: Value) => Promise<unknown>
  } = $props()

  const field = new FieldSave<Value>(untrack(() => value), () => ({ confirm, check, onsave }))
  let root: HTMLDivElement

  $effect(() => {
    const incoming = value
    untrack(() => field.adopt(incoming))
  })

  const needsValue = $derived(message !== '')

  const issueKey = issueNode()
  const fieldId = newFieldId()

  const hasError = $derived(needsValue || field.error !== null)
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
    if (commitPolicy(kind) !== event || field.busy) return
    void returningFocus(root.querySelector<HTMLElement>('input, select'), () => field.save(next))
  }
</script>

<div class="field" bind:this={root} class:invalid={needsValue || field.error !== null} class:warned class:checkbox={kind === 'checkbox'}>
  {#if !hideLabel}
    <span class="title">{label}</span>
  {/if}
  {#if kind === 'checkbox'}
    <Checkbox {label} checked={field.shown as boolean} disabled={disabled || field.busy} onchange={(v) => commit(v, 'change')} />
  {:else if kind === 'select'}
    <Select {label} {options} {groups} {optionLabel} disabled={disabled || field.busy} invalid={needsValue || field.error !== null} value={field.shown as string} onchange={(v) => commit(v, 'change')} />
  {:else}
    <TextInput
      {label}
      value={field.shown as string}
      {placeholder}
      disabled={disabled || field.busy}
      invalid={needsValue || field.error !== null}
      warning={warned}
      oninput={(v) => {
        field.shown = v
        oninput?.(v)
      }}
      onblur={(v) => commit(v, 'blur')}
      onkeydown={(e) => {
        if (e.key === 'Enter') e.currentTarget.blur()
      }}
    />
  {/if}
  {#if needsValue}<Message text={messageText(message)} />{/if}
  {#if needsValue && review}<ReviewButton onclick={() => void field.review()} />{/if}
  {#if field.error}<Message text={field.error} />{/if}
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
