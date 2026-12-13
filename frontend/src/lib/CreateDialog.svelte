<script lang="ts">
  import LabeledField from './ui/LabeledField.svelte'
  import Message from './ui/Message.svelte'
  import TextInput from './ui/TextInput.svelte'
  import { FIELD, TEXT } from './dictionary'
  import Modal from './Modal.svelte'
  import Select from './ui/Select.svelte'
  import Checkbox from './ui/Checkbox.svelte'
  import { untrack } from 'svelte'
  import type { FieldError } from '../api/http'
  import { submitCreate, suggestDtoName } from './actions'
  import { createTitle, initialValues, linkTableOptions, NEW_FILE, withLink, withName, type CreateRequest } from './createDialog'
  import { OBJECT_TYPE, refName } from './fieldType'
  import { HTTP_METHODS } from './panel/requests'
  import { errorsOf, fieldMessage, messageText } from './ui/fieldErrors'
  import { notifyError } from './toasts.svelte'
  import { treeStore } from './state.svelte'

  let { request, onclose }: { request: CreateRequest; onclose: () => void } = $props()

  const kind = $derived(request.kind)
  const options = $derived(request.kind === 'entity' ? linkTableOptions(request.anchor) : [])
  const templates = $derived(request.kind === 'service' ? request.templates : [])
  const fileIds = $derived(request.kind === 'endpointDto' ? [...request.files.map((f) => f.id), NEW_FILE] : [])
  const fileLabel = (id: string) => {
    if (id === NEW_FILE) return TEXT.newFile
    const file = request.kind === 'endpointDto' ? request.files.find((f) => f.id === id) : undefined
    return refName(file?.name ?? '', id)
  }
  let values = $state(untrack(() => initialValues(request, treeStore.fieldTypes)))
  let errors = $state<FieldError[]>([])
  let busy = $state(false)

  $effect(() => {
    if (request.kind !== 'endpointDto') return
    void suggestDtoName(request.anchor, request.section)
      .then((name) => {
        if (values.name === '') values = { ...values, name }
      })
      .catch(notifyError)
  })

  async function submit() {
    busy = true
    errors = []
    try {
      await submitCreate(request, $state.snapshot(values))
    } catch (failure) {
      const list = errorsOf(failure)
      if (list.length === 0) notifyError(failure)
      else {
        errors = list.filter((e) => e.name !== '')
        const form = list.find((e) => e.name === '')
        if (form) notifyError(new Error(form.message))
      }
    } finally {
      busy = false
    }
  }
</script>

{#snippet below(name: string)}
  {#if fieldMessage(errors, name)}
    <Message text={messageText(fieldMessage(errors, name))} />
  {/if}
{/snippet}

{#snippet fields()}
  <LabeledField title={FIELD.name}>
    <TextInput label={FIELD.name} bind:value={() => values.name, (name) => (values = withName(kind, values, name))} />
    {@render below('name')}
  </LabeledField>
  {#if kind === 'service'}
    <LabeledField title={FIELD.template}>
      <Select label={FIELD.template} bind:value={values.template} options={templates} />
      {@render below('template')}
    </LabeledField>
  {/if}
  {#if kind === 'field'}
    <LabeledField title={FIELD.type}>
      <Select label={FIELD.type} bind:value={values.type} options={treeStore.fieldTypes} />
      {@render below('type')}
    </LabeledField>
    {#if values.type === OBJECT_TYPE && request.kind === 'field'}
      <LabeledField title={FIELD.dto}>
        <Select label={FIELD.dto} value={values.dtoId} groups={request.groups} onchange={(dtoId) => (values = { ...values, dtoId })} />
        {@render below('dto_id')}
      </LabeledField>
    {/if}
  {/if}
  {#if kind === 'endpointDto'}
    <LabeledField title={FIELD.file}>
      <Select label={FIELD.file} value={values.file} options={fileIds} optionLabel={fileLabel} onchange={(file) => (values = { ...values, file })} />
      {@render below('file_id')}
    </LabeledField>
    {#if values.file === NEW_FILE}
      <LabeledField title={TEXT.newFile}>
        <TextInput label={TEXT.newFile} bind:value={values.fileName} />
        {@render below('file_name')}
      </LabeledField>
    {/if}
  {/if}
  {#if kind === 'endpoint'}
    <LabeledField title={FIELD.method}>
      <Select label={FIELD.method} bind:value={values.method} options={HTTP_METHODS} />
      {@render below('method')}
    </LabeledField>
  {/if}
  {#if kind === 'controller' || kind === 'endpoint'}
    <LabeledField title={FIELD.path}>
      <TextInput label={FIELD.path} bind:value={values.path} />
      {@render below('path')}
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
            onchange={(table) => (values = withLink(values, i as 0 | 1, table))}
          />
          {@render below(`link_tables[${i}]`)}
        </LabeledField>
      {/each}
    {/if}
  {/if}
{/snippet}

<Modal title={createTitle(kind)} ready={!busy} {busy} confirmLabel={TEXT.create} onconfirm={submit} oncancel={onclose} children={fields} />

<style>
  p {
    margin: 0 0 0.75rem;
  }
  .m2m {
    margin: 0 0 0.75rem;
  }
</style>
