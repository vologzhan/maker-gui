<script lang="ts">
  import LabeledField from './ui/LabeledField.svelte'
  import TextInput from './ui/TextInput.svelte'
  import { FIELD, TEXT } from './dictionary'
  import Modal from './Modal.svelte'
  import Select from './ui/Select.svelte'
  import { untrack } from 'svelte'
  import { submitCreate } from './actions'
  import { createTitle, emptyValues, isReady, linkTableOptions, withName, type CreateRequest } from './createDialog'
  import { HTTP_METHODS } from './panel/requests'
  import { errorText } from './toasts.svelte'

  let { request, onclose }: { request: CreateRequest; onclose: () => void } = $props()

  const kind = $derived(request.kind)
  const options = $derived(request.kind === 'm2m' ? linkTableOptions(request.anchor) : [])
  const templates = $derived(request.kind === 'service' ? request.templates : [])
  let values = $state(untrack(() => emptyValues(request.kind === 'service' ? request.templates : [])))
  let error = $state('')
  let busy = $state(false)
  const ready = $derived(!busy && isReady(kind, values))

  async function submit() {
    if (!ready) return
    busy = true
    error = ''
    try {
      await submitCreate(request, $state.snapshot(values))
    } catch (failure) {
      error = errorText(failure)
    } finally {
      busy = false
    }
  }
</script>

{#snippet fields()}
  {#if kind === 'm2m'}
    <p>{TEXT.m2mHint}</p>
  {/if}
  <LabeledField title={FIELD.name}>
    <TextInput label={FIELD.name} bind:value={() => values.name, (name) => (values = withName(kind, values, name))} />
  </LabeledField>
  {#if kind === 'service'}
    <LabeledField title={FIELD.template}>
      <Select label={FIELD.template} bind:value={values.template} options={templates} />
    </LabeledField>
  {/if}
  {#if kind === 'endpoint'}
    <LabeledField title={FIELD.method}>
      <Select label={FIELD.method} bind:value={values.method} options={HTTP_METHODS} />
    </LabeledField>
  {/if}
  {#if kind === 'controller' || kind === 'endpoint'}
    <LabeledField title={FIELD.path}>
      <TextInput label={FIELD.path} bind:value={values.path} />
    </LabeledField>
  {/if}
  {#if kind === 'm2m'}
    <LabeledField title={TEXT.firstTable}>
      <Select label={TEXT.firstTable} bind:value={values.links[0]} {options} placeholder={TEXT.choose} />
    </LabeledField>
    <LabeledField title={TEXT.secondTable}>
      <Select label={TEXT.secondTable} bind:value={values.links[1]} {options} placeholder={TEXT.choose} />
    </LabeledField>
  {/if}
{/snippet}

<Modal title={createTitle(kind)} {error} {ready} confirmLabel={TEXT.create} onconfirm={submit} oncancel={onclose} children={fields} />

<style>
  p {
    margin: 0 0 12px;
  }
</style>
