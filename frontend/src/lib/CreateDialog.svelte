<script lang="ts">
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
  <label>
    {FIELD.name}
    <TextInput bind:value={() => values.name, (name) => (values = withName(kind, values, name))} />
  </label>
  {#if kind === 'service'}
    <label>
      {FIELD.template}
      <Select bind:value={values.template} options={templates} />
    </label>
  {/if}
  {#if kind === 'endpoint'}
    <label>
      {FIELD.method}
      <Select bind:value={values.method} options={HTTP_METHODS} />
    </label>
  {/if}
  {#if kind === 'controller' || kind === 'endpoint'}
    <label>
      {FIELD.path}
      <TextInput bind:value={values.path} />
    </label>
  {/if}
  {#if kind === 'm2m'}
    <label>
      {TEXT.firstTable}
      <Select bind:value={values.links[0]} {options} placeholder={TEXT.choose} />
    </label>
    <label>
      {TEXT.secondTable}
      <Select bind:value={values.links[1]} {options} placeholder={TEXT.choose} />
    </label>
  {/if}
{/snippet}

<Modal title={createTitle(kind)} {error} {ready} confirmLabel={TEXT.create} onconfirm={submit} oncancel={onclose} children={fields} />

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
</style>
