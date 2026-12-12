<script lang="ts">
  import LabeledField from './ui/LabeledField.svelte'
  import TextInput from './ui/TextInput.svelte'
  import { FIELD, TEXT } from './dictionary'
  import Modal from './Modal.svelte'
  import Select from './ui/Select.svelte'
  import Checkbox from './ui/Checkbox.svelte'
  import { untrack } from 'svelte'
  import { submitCreate } from './actions'
  import { createTitle, emptyValues, isReady, linkTableOptions, withLink, withName, type CreateRequest } from './createDialog'
  import { HTTP_METHODS } from './panel/requests'
  import { errorText } from './toasts.svelte'

  let { request, onclose }: { request: CreateRequest; onclose: () => void } = $props()

  const kind = $derived(request.kind)
  const options = $derived(request.kind === 'entity' ? linkTableOptions(request.anchor) : [])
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
  {#if kind === 'entity'}
    <div class="m2m">
      <Checkbox text={TEXT.m2m} checked={values.m2m} onchange={(m2m) => (values = { ...values, m2m })} />
    </div>
    {#if values.m2m}
      <p>{TEXT.m2mHint}</p>
      {#each [TEXT.firstTable, TEXT.secondTable] as title, i (i)}
        <LabeledField {title}>
          <Select
            label={title}
            value={values.links[i]}
            {options}
            placeholder={TEXT.choose}
            onchange={(table) => (values = withLink(values, i as 0 | 1, table))}
          />
        </LabeledField>
      {/each}
    {/if}
  {/if}
{/snippet}

<Modal title={createTitle(kind)} {error} {ready} confirmLabel={TEXT.create} onconfirm={submit} oncancel={onclose} children={fields} />

<style>
  p {
    margin: 0 0 12px;
  }
  .m2m {
    margin: 0 0 12px;
  }
</style>
