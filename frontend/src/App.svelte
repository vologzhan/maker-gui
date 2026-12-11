<script lang="ts">
  import { onMount } from 'svelte'
  import SplitPane from './lib/SplitPane.svelte'
  import Tree from './lib/Tree.svelte'
  import Toasts from './lib/Toasts.svelte'
  import CreateDialog from './lib/CreateDialog.svelte'
  import { createDialog } from './lib/createDialog.svelte'
  import Panel from './lib/panel/Panel.svelte'
  import { treeStore } from './lib/state.svelte'
  import { notifyError } from './lib/toasts.svelte'
  import { pageTitle } from './lib/pageTitle'

  $effect(() => {
    document.title = pageTitle(treeStore.selected)
  })

  onMount(() => {
    const onHash = () => treeStore.onHashChange()
    window.addEventListener('hashchange', onHash)
    treeStore.reload().catch(notifyError)
    return () => window.removeEventListener('hashchange', onHash)
  })
</script>

<SplitPane>
  {#snippet left()}
    <Tree />
  {/snippet}
  {#snippet right()}
    <Panel />
  {/snippet}
</SplitPane>
<Toasts />
{#if createDialog.request}
  {#key createDialog.request}
    <CreateDialog request={createDialog.request} onclose={() => (createDialog.request = null)} />
  {/key}
{/if}
