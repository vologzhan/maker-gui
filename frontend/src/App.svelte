<script lang="ts">
  import { onMount } from 'svelte'
  import SplitPane from './lib/SplitPane.svelte'
  import Tree from './lib/Tree.svelte'
  import Toasts from './lib/Toasts.svelte'
  import CreateDialog from './lib/CreateDialog.svelte'
  import LinkedDialog from './lib/ui/LinkedDialog.svelte'
  import { cancelLinked, confirmLinked, linkedChange, setLinkChoices } from './lib/linkedChange.svelte'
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
{#if linkedChange.active}
  {@const a = linkedChange.active}
  <LinkedDialog
    title={a.title}
    text={a.text}
    parts={a.parts}
    warning={a.warning}
    requireName={a.requireName}
    links={a.links}
    notes={a.notes}
    choices={a.choices}
    onchoices={setLinkChoices}
    confirmLabel={a.confirmLabel}
    confirmVariant={a.confirmVariant}
    error={a.error}
    busy={a.busy}
    locked={a.gone}
    onconfirm={() => void confirmLinked()}
    oncancel={cancelLinked}
  />
{/if}
{#if createDialog.request}
  {#key createDialog.request}
    <CreateDialog request={createDialog.request} onclose={() => (createDialog.request = null)} />
  {/key}
{/if}
