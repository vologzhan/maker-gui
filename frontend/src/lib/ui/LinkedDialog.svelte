<script lang="ts">
  import Modal from '../Modal.svelte'
  import ChoiceList, { type LinkView } from './ChoiceList.svelte'
  import Message from './Message.svelte'
  import RemovedSummary, { type RemovedPart } from './RemovedSummary.svelte'
  import LabeledField from './LabeledField.svelte'
  import TextInput from './TextInput.svelte'
  import { TEXT } from '../dictionary'
  import { shownRows, type Choices } from '../linkedRows'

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

  function start(root: HTMLElement) {
    const typedName = requireName !== null ? root.querySelector<HTMLInputElement>('input:not([type=radio])') : null
    const choice = confirmVariant !== 'danger' ? root.querySelector<HTMLInputElement>('input[type=radio]:checked') : null
    const confirm = root.querySelector<HTMLButtonElement>('.actions button:last-child')
    ;(typedName ?? choice ?? confirm)?.focus()
  }
</script>

{#snippet content()}
  <RemovedSummary phrase={text} {parts} />
  {#if warning}
    <div class="warnings">
      {#each warning.split('\n') as line (line)}
        <Message text={line} warning />
      {/each}
    </div>
  {/if}
  <ChoiceList {links} {choices} onchange={onchoices} />
  {#if requireName !== null}
    <LabeledField title={TEXT.confirmName(requireName)}>
      <TextInput label={TEXT.confirmName(requireName)} bind:value={typed} />
    </LabeledField>
  {/if}
{/snippet}

<Modal {title} {ready} {wide} {busy} {error} {confirmLabel} {confirmVariant} {start} {onconfirm} {oncancel} children={content} />

<style>
  .warnings {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    margin: 0 0 0.75rem;
  }
</style>
