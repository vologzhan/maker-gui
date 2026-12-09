<script lang="ts">
  import type { TreeService } from '../../api/response/tree'
  import { service } from '../../api/controller/service'
  import { reportSaveError, saveForm } from '../actions'
  import { treeStore } from '../state.svelte'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import ComposeBlock from './ComposeBlock.svelte'
  import PanelHeader from './PanelHeader.svelte'
  import { hasNameEdit, nameInput } from '../names'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeService)
  const fixed = $derived(data.fixed)
  const sections = $derived(node.children.filter((c) => c.kind === 'controllers' || c.kind === 'entities'))

  function reload() {
    saveForm(() => service.reload({})).catch(reportSaveError)
  }

  function openSection(section: TreeNode) {
    treeStore.select(section)
    treeStore.expandWithAncestors(node)
  }
</script>

<div class="service">
  <PanelHeader {node} heading={data.name} deletable={!fixed} />
  <Field
    label="Имя сервиса"
    value={nameInput(data.default_name, data.name)}
    disabled={fixed}
    onsave={(v) => (hasNameEdit(data.default_name, v as string) ? saveForm(() => service.update({ id: node.id, name: v as string })) : Promise.resolve())}
  />
  <p>Шаблон: <strong>{data.template}</strong>{fixed ? ' (фиксированный сервис)' : ''}</p>
  <ul class="flags">
    <li>Таблицы: {data.has_entities ? 'да' : 'нет'}</li>
    <li>Группы контроллеров: {data.has_controllers ? 'да' : 'нет'}</li>
    <li>Поля DTO: {data.has_fields ? 'да' : 'нет'}</li>
    <li>Пути в коде: {data.route_paths ? 'да' : 'нет'}</li>
    <li>Общие типы: {data.shared_types ? 'да' : 'нет'}</li>
  </ul>
  <ul class="sections">
    {#each sections as section (section.key)}
      <li><button class="link" onclick={() => openSection(section)}>{section.name}</button></li>
    {/each}
  </ul>
  <ComposeBlock id={node.id} />
  <button onclick={reload}>↻ Перечитать</button>
</div>

<style>
  .sections {
    list-style: none;
    margin: 8px 0 12px;
    padding: 0;
  }
  .link {
    border: none;
    background: none;
    padding: 2px 0;
    font: inherit;
    color: var(--accent, #4a7bd0);
    cursor: pointer;
  }
  .flags {
    margin: 8px 0 12px;
    padding-left: 18px;
    font-size: 13px;
  }
</style>
