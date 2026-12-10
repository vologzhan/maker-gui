<script lang="ts">
  import { onMount } from 'svelte'
  import SplitPane from './lib/SplitPane.svelte'
  import Tree from './lib/Tree.svelte'
  import Toasts from './lib/Toasts.svelte'
  import M2mDialog from './lib/M2mDialog.svelte'
  import { m2mDialog } from './lib/m2mDialog.svelte'
  import Panel from './lib/panel/Panel.svelte'
  import { treeStore } from './lib/state.svelte'
  import { notifyError } from './lib/toasts.svelte'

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
{#if m2mDialog.anchor}
  <M2mDialog anchor={m2mDialog.anchor} onclose={() => (m2mDialog.anchor = null)} />
{/if}
