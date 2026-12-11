<script lang="ts">
  import { treeStore } from '../state.svelte'
  import ServicePanel from './ServicePanel.svelte'
  import SectionPanel from './SectionPanel.svelte'
  import EntityForm from './EntityForm.svelte'
  import ControllerForm from './ControllerForm.svelte'
  import EndpointForm from './EndpointForm.svelte'
  import MigrationBanner from './MigrationBanner.svelte'
  import { backLink } from './backLink'
  import HomePanel from './HomePanel.svelte'
</script>

<div class="panel">
  {#if treeStore.selected}
    {@const node = treeStore.selected}
    {@const back = backLink(node)}
    <!-- шапка постоянной высоты: «← назад» и сразу за ним миграция сервиса — её появление не сдвигает страницу -->
    <div class="header">
      <button class="link back" onclick={() => treeStore.select(back.node)}>← {back.label}</button>
      <MigrationBanner {node} />
    </div>
    <!-- страница узла: подсвечивается целиком при наведении на корзину в заголовке -->
    <div class="page">
      {#key node.key}
        {#if node.kind === 'service'}
          <ServicePanel {node} />
        {:else if node.kind === 'entities' || node.kind === 'controllers'}
          <SectionPanel {node} />
        {:else if node.kind === 'entity'}
          <EntityForm {node} />
        {:else if node.kind === 'controller'}
          <ControllerForm {node} />
        {:else if node.kind === 'endpoint'}
          <EndpointForm {node} />
        {/if}
      {/key}
    </div>
  {:else}
    <div class="home"><HomePanel services={treeStore.roots} /></div>
  {/if}
</div>

<style>
  /* шапка — на всю ширину панели (миграция сразу за «← назад»), содержимое — по ширине контента */
  .panel {
    padding: 16px;
  }
  .home {
    max-width: var(--content-width);
  }
  /* поля страницы — чтобы подсветка удаления не прилегала к содержимому вплотную */
  .page {
    margin: 0 -8px;
    padding: 0 8px 8px;
    border-radius: 6px;
    max-width: var(--content-width);
  }
  .header {
    position: relative;
    display: flex;
    align-items: center;
    gap: 16px;
    height: 32px;
    margin-bottom: 8px;
  }
  .back {
    flex: none;
    font-size: var(--font-base);
  }
</style>
