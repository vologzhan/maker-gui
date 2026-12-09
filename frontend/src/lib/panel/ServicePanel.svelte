<script lang="ts">
  import type { TreeService } from '../../api/response/tree'
  import { service } from '../../api/controller/service'
  import { saveForm } from '../actions'
  import { treeStore } from '../state.svelte'
  import { sectionTitle, type TreeNode } from '../tree'
  import Field from './Field.svelte'
  import ComposeBlock from './ComposeBlock.svelte'
  import PageHeader from './PageHeader.svelte'
  import { hasNameEdit, nameInput } from '../names'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeService)
  const fixed = $derived(data.fixed)
  const sections = $derived(node.children.filter((c) => c.kind === 'controllers' || c.kind === 'entities'))

  function openSection(section: TreeNode) {
    treeStore.select(section)
    treeStore.expandWithAncestors(node)
  }
</script>

<div class="service">
  <PageHeader {node} heading={data.name} deletable={!fixed} />
  <p class="template">{data.template}</p>
  <div class="sections">
    {#each sections as section (section.key)}
      <button class="link" onclick={() => openSection(section)}>{`${sectionTitle(section)} · ${section.children.length}`}</button>
    {/each}
  </div>
  <Field
    label="Имя сервиса"
    value={nameInput(data.default_name, data.name)}
    disabled={fixed}
    onsave={(v) => (hasNameEdit(data.default_name, v as string) ? saveForm(() => service.update({ id: node.id, name: v as string })) : Promise.resolve())}
  />
  <ComposeBlock id={node.id} />
</div>

<style>
  .template {
    margin: 0 0 8px;
    color: var(--muted);
    font-size: 14px;
  }
  .sections {
    display: flex;
    flex-wrap: wrap;
    gap: 16px;
    margin: 0 0 12px;
  }
</style>
