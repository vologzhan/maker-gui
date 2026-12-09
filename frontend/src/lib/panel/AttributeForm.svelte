<script lang="ts">
  import type { TreeAttribute } from '../../api/response/tree'
  import { attribute } from '../../api/controller/attribute'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import { attributeUpdate, type AttributeChange } from './requests'

  let { node }: { node: TreeNode } = $props()

  // Данные берутся из текущего дерева: после перечитывания (в том числе 409) форма видит свежие значения.
  const d = $derived(node.data as TreeAttribute)

  function save(change: AttributeChange) {
    return saveForm(() => attribute.update(attributeUpdate(d, change)))
  }
</script>

<div>
  <h2>{d.name_db}</h2>
  <Field label="Тип в БД" value={d.type_db} missing={node.missing.includes('type_db')} onsave={(v) => save({ type_db: v as string })} />
  <Field label="Значение по умолчанию" value={d.default} onsave={(v) => save({ default: v as string })} />
  <Field label="Таблица внешнего ключа" value={d.fk_table} onsave={(v) => save({ fk_table: v as string })} />
  <Field label="Тип внешнего ключа" value={d.fk_type} onsave={(v) => save({ fk_type: v as string })} />
  <Field label="Может быть NULL" kind="checkbox" value={d.nullable} onsave={(v) => save({ nullable: v as boolean })} />
  <Field label="Первичный ключ" kind="checkbox" value={d.primary_key} onsave={(v) => save({ primary_key: v as boolean })} />
</div>
