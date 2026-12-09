<script lang="ts">
  import type { TreeField } from '../../api/response/tree'
  import { field } from '../../api/controller/field'
  import { saveForm } from '../actions'
  import { dtoNamesOf, fieldLocks, partOf, sourceOptions, typeOptions } from '../fieldType'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import { fieldUpdate, type FieldChange } from './requests'

  let { node }: { node: TreeNode } = $props()

  const d = $derived(node.data as TreeField)
  const locks = $derived(fieldLocks(partOf(node), d.source))
  const types = $derived(typeOptions(dtoNamesOf(node)))

  function save(change: FieldChange) {
    return saveForm(() => field.update(fieldUpdate(d, change)))
  }
</script>

<div>
  <h2>Поле</h2>
  {#if d.error}
    <p class="error" role="alert">Тип в коде не распознан: {d.error}</p>
  {/if}
  <Field label="Имя" value={d.name} disabled={locks.name} missing={node.missing.includes('name')} onsave={(v) => save({ name: v as string })} />
  <Field label="Тип" kind="select" options={types} value={d.type} missing={node.missing.includes('type')} onsave={(v) => save({ type: v as string })} />
  <Field label="Массив" kind="checkbox" value={d.array} onsave={(v) => save({ array: v as boolean })} />
  <Field label="Необязательное" kind="checkbox" value={d.optional} onsave={(v) => save({ optional: v as boolean })} />
  {#if locks.hasSource}
    <Field label="Источник" kind="select" options={sourceOptions(locks.source)} value={d.source} disabled={locks.source} missing={node.missing.includes('source')} onsave={(v) => save({ source: v as string })} />
  {/if}
</div>

<style>
  .error {
    color: #a12020;
  }
</style>
