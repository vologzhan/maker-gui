<script lang="ts">
  import type { TreeDto } from '../../api/response/tree'
  import { dto } from '../../api/controller/dto'
  import { menuItems, runCreate, saveForm, type CreateItem } from '../actions'
  import { treeStore } from '../state.svelte'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'

  let { node }: { node: TreeNode } = $props()

  const d = $derived(node.data as TreeDto)
  const creates = $derived(menuItems(node, []).filter((item): item is CreateItem => item.op === 'create'))
</script>

<div>
  <h2>DTO-тип</h2>
  <Field label="Имя" value={d.name} onsave={(v) => saveForm(() => dto.update({ id: node.id, name: v as string }))} />
  <h3>Поля</h3>
  {#if creates.length > 0}
    <button onclick={() => runCreate(creates[0])}>Создать поле</button>
  {/if}
  {#if node.children.length === 0}
    <p class="hint">Полей пока нет.</p>
  {:else}
    <ul>
      {#each node.children as child (child.key)}
        <li><button class="link" onclick={() => treeStore.select(child)}>{child.name}</button></li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .hint {
    color: #7a8294;
  }
  .link {
    border: none;
    background: none;
    padding: 2px 0;
    font: inherit;
    color: var(--accent, #4a7bd0);
    cursor: pointer;
  }
</style>
