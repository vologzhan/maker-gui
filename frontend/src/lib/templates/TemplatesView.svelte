<script lang="ts">
  import { onMount } from 'svelte'
  import { getTemplateTree } from '../api'
  import { buildTree, indexFiles, type FileEntry } from '../render'
  import { navigate } from '../router.svelte'
  import Tree from '../Tree.svelte'
  import CodeView from '../CodeView.svelte'
  import Legend from '../Legend.svelte'

  let { set, path }: { set: string; path: string } = $props()

  let tree = $state<FileEntry[] | null>(null)
  let error = $state<string | null>(null)

  const files = $derived(indexFiles(tree ?? []))
  const file = $derived(path ? files.get(path) : undefined)

  onMount(() => {
    getTemplateTree(set)
      .then((res) => (tree = buildTree(res.items)))
      .catch((e: Error) => (error = e.message))
  })
</script>

<div class="templates">
  <aside>
    <div class="legend"><Legend /></div>
    {#if error}
      <p class="error">Не удалось загрузить шаблоны: {error}</p>
    {:else if tree === null}
      <p class="muted pad">Загрузка…</p>
    {:else}
      <Tree items={tree} selected={path || null} onselect={(p) => navigate('templates', p)} />
    {/if}
  </aside>

  <section>
    {#if file}
      <CodeView path={file.path} content={file.content} />
    {:else if path && tree}
      <p class="error">Шаблон {path} не найден</p>
    {:else if tree}
      <p class="muted pad">Выберите файл шаблона слева</p>
    {/if}
  </section>
</div>

<style>
  .templates {
    display: grid;
    grid-template-columns: minmax(240px, 340px) 1fr;
    height: 100%;
    min-height: 0;
  }
  aside {
    overflow: auto;
    border-right: 1px solid var(--border);
    background: var(--bg-panel);
    font-family: var(--mono);
    font-size: 13px;
    padding-bottom: 8px;
  }
  .legend {
    padding: 10px 12px;
    border-bottom: 1px solid var(--border);
    font-family: system-ui, sans-serif;
  }
  section {
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }
  .error {
    padding: 16px;
  }
</style>
