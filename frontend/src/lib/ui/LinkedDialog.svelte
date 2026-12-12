<script lang="ts">
  import Modal from '../Modal.svelte'
  import ChoiceList, { type LinkView } from './ChoiceList.svelte'
  import Message from './Message.svelte'
  import RemovedSummary, { type RemovedPart } from './RemovedSummary.svelte'
  import LabeledField from './LabeledField.svelte'
  import TextInput from './TextInput.svelte'
  import { TEXT } from '../dictionary'
  import { actionOf, shownRows, type Choices } from '../linkedRows'

  let {
    title,
    text,
    parts = [],
    warning = '',
    requireName = null,
    links = [],
    choices = {},
    onchoices,
    confirmLabel,
    confirmVariant = 'primary',
    error = '',
    busy = false,
    locked = false,
    onconfirm,
    oncancel,
  }: {
    title: string
    text: string
    parts?: RemovedPart[]
    warning?: string
    requireName?: string | null
    links?: LinkView[]
    choices?: Choices
    onchoices: (next: Choices) => void
    confirmLabel: string
    confirmVariant?: 'primary' | 'danger'
    error?: string
    busy?: boolean
    locked?: boolean
    onconfirm: () => void
    oncancel: () => void
  } = $props()

  let typed = $state('')
  const shown = $derived(shownRows(links, choices))
  const ready = $derived(!locked && (requireName === null || typed === requireName))
  const wide = $derived(shown.length > 0)
  const notes = $derived(
    [...new Set(shown.filter((s) => actionOf(s.row, choices) === 'unlink').map((s) => unlinkHint(s.row.kind)))],
  )

  function unlinkHint(kind: string): string {
    if (kind === 'field') return TEXT.unlinkFieldHint

    return kind === 'table' ? TEXT.unlinkTableHint : TEXT.unlinkColumnHint
  }

  function start(root: HTMLElement) {
    const typedName = requireName !== null ? root.querySelector<HTMLInputElement>('input:not([type=radio])') : null
    const choice = confirmVariant !== 'danger' ? root.querySelector<HTMLInputElement>('input[type=radio]:checked') : null
    const cancel = [...root.querySelectorAll('button')].find((b) => b.textContent.trim() === TEXT.cancel)
    ;(typedName ?? choice ?? cancel)?.focus()
  }
</script>

{#snippet content()}
  <RemovedSummary phrase={text} {parts} />
  {#if warning}
    <Message text={warning} warning />
  {/if}
  <ChoiceList {links} {choices} onchange={onchoices} />
  {#each notes as note (note)}
    <Message text={note} hint />
  {/each}
  {#if requireName !== null}
    <LabeledField title={TEXT.confirmName(requireName)}>
      <TextInput label={TEXT.confirmName(requireName)} bind:value={typed} />
    </LabeledField>
  {/if}
{/snippet}

<Modal {title} {ready} {wide} {busy} {error} {confirmLabel} {confirmVariant} {start} {onconfirm} {oncancel} children={content} />
