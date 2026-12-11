<script lang="ts">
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
    <label>
      {TEXT.confirmName(requireName)}
      <input bind:value={typed} />
    </label>
  {/if}
{/snippet}

<Modal {title} {ready} {confirmLabel} confirmVariant="danger" {onconfirm} {oncancel} children={content} />

<style>
  p {
    margin: 0 0 12px;
  }
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin-bottom: 12px;
  }
  input {
    font: inherit;
    padding: 4px 6px;
  }
</style>
