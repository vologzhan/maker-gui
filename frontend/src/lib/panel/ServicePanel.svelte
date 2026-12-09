<script lang="ts">
  import type { TreeService } from '../../api/response/tree'
  import { service } from '../../api/controller/service'
  import { reportSaveError, saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import { hasNameEdit, nameInput } from '../names'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeService)
  const fixed = $derived(data.fixed)

  function reload() {
    saveForm(() => service.reload({})).catch(reportSaveError)
  }
</script>

<div class="service">
  <h2>{data.name}</h2>
  <Field
    label="Имя сервиса"
    value={nameInput(data.default_name, data.name)}
    disabled={fixed}
    onsave={(v) => (hasNameEdit(data.default_name, v as string) ? saveForm(() => service.update({ id: node.id, name: v as string })) : Promise.resolve())}
  />
  <p>Шаблон: <strong>{data.template}</strong>{fixed ? ' (фиксированный сервис)' : ''}</p>
  <ul class="flags">
    <li>Таблицы: {data.has_entities ? 'да' : 'нет'}</li>
    <li>Контроллеры: {data.has_controllers ? 'да' : 'нет'}</li>
    <li>Поля DTO: {data.has_fields ? 'да' : 'нет'}</li>
    <li>Пути в коде: {data.route_paths ? 'да' : 'нет'}</li>
    <li>Общие типы: {data.shared_types ? 'да' : 'нет'}</li>
  </ul>
  <button onclick={reload}>↻ Перечитать</button>
</div>

<style>
  .flags {
    margin: 8px 0 12px;
    padding-left: 18px;
    font-size: 13px;
  }
</style>
