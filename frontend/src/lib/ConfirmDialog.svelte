<script lang="ts">
  import LabeledField from './ui/LabeledField.svelte'
  import TextInput from './ui/TextInput.svelte'
  import { TEXT } from './dictionary'
  import Modal from './Modal.svelte'

  let {
    title,
    text,
    requireName = null,
    confirmLabel,
    onconfirm,
    oncancel,
  }: {
    title: string
    text: string
    requireName?: string | null
    confirmLabel: string
    onconfirm: () => void
    oncancel: () => void
  } = $props()

  let typed = $state('')
  const ready = $derived(requireName === null || typed === requireName)
</script>

{#snippet content()}
  <p>{text}</p>
  {#if requireName !== null}
    <LabeledField title={TEXT.confirmName(requireName)}>
      <TextInput label={TEXT.confirmName(requireName)} bind:value={typed} />
    </LabeledField>
  {/if}
{/snippet}

<Modal {title} {ready} {confirmLabel} confirmVariant="danger" {onconfirm} {oncancel} children={content} />

<style>
  p {
    margin: 0 0 12px;
  }
</style>
