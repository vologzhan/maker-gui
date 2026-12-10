<script lang="ts">
  import type { TreeService } from '../../api/response/tree'
  import { service } from '../../api/controller/service'
  import { saveForm } from '../actions'
  import { treeStore } from '../state.svelte'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import ComposeBlock from './ComposeBlock.svelte'
  import PageHeader from './PageHeader.svelte'
  import { hasNameEdit, nameInput, namePlaceholder } from '../names'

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
  <PageHeader {node}>
    {#snippet meta()}<span class="template">{data.template}</span>{/snippet}
  </PageHeader>
  <Field
    label="Имя"
    value={nameInput(data.default_name, data.name)}
    placeholder={namePlaceholder(data.default_name, data.name)}
    disabled={fixed}
    onsave={(v) => (hasNameEdit(data.default_name, v as string) ? saveForm(() => service.update({ id: node.id, name: v as string })) : Promise.resolve())}
  />
  <ul class="sections">
    {#each sections as section (section.key)}
      <li><button class="link" onclick={() => openSection(section)}>{`${section.name} · ${section.children.length}`}</button></li>
    {/each}
  </ul>
  <ComposeBlock id={node.id} />
</div>

<style>
  .template {
    color: var(--muted);
    font-size: 14px;
  }
  .sections {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
    margin: 4px 0 12px;
    padding: 0;
    list-style: none;
  }
</style>
