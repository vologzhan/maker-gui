<script lang="ts">
  import { applyMigration, migrationOf, serviceNodeOf } from '../migration'
  import { migrationErrors } from '../migrationErrors.svelte'
  import type { TreeNode } from '../tree'
  import ToggleLink from './ToggleLink.svelte'

  let { node }: { node: TreeNode } = $props()

  const serviceNode = $derived(serviceNodeOf(node))
  const migration = $derived(migrationOf(node))
  const error = $derived(serviceNode ? migrationErrors[serviceNode.id] : undefined)
  /** Что раскрыто под шапкой: SQL или текст ошибки — одно из двух, открытие одного закрывает другое. */
  let shown = $state<'sql' | 'error' | null>(null)
  const toggle = (what: 'sql' | 'error') => (shown = shown === what ? null : what)

  /** «Применить»: при ошибке она сразу раскрывается (вместо открытого SQL). */
  async function apply(service: TreeNode) {
    if (!(await applyMigration(service))) shown = 'error'
  }
</script>

{#if serviceNode && (migration || error)}
  <!-- в шапке панели сразу за «← назад»: одна строка; SQL и ошибка — всплывающим блоком под ней -->
  <div class="migration">
    <div class="banner">
      {#if migration}
        <span class="name">Непримененная миграция {migration.name}</span>
        <button onclick={() => apply(serviceNode)}>Применить</button>
        <ToggleLink open={shown === 'sql'} showText="Показать SQL" hideText="Скрыть SQL" onclick={() => toggle('sql')} />
      {:else}
        <span class="failed">Ошибка миграции</span>
      {/if}
      {#if error}
        <ToggleLink open={shown === 'error'} showText="Показать Error" hideText="Скрыть Error" danger onclick={() => toggle('error')} />
      {/if}
    </div>
    {#if (migration && shown === 'sql') || (error && shown === 'error')}
      <div class="popup">
        {#if migration && shown === 'sql'}
          <div class="sql">
            <span class="label">UP</span>
            <pre>{migration.up}</pre>
          </div>
          <div class="sql">
            <span class="label">DOWN</span>
            <pre>{migration.down}</pre>
          </div>
        {/if}
        {#if error && shown === 'error'}
          <pre class="error" role="alert">{error}</pre>
        {/if}
      </div>
    {/if}
  </div>
{/if}

<style>
  /* в шапке панели — одна строка: появление не меняет высоту шапки */
  .banner {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    border: 1px solid #e0b860;
    background: #fff8e6;
    border-radius: 6px;
    padding: 2px 10px;
    font-size: var(--font-base);
    white-space: nowrap;
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .failed {
    color: var(--danger);
  }
  .migration {
    position: relative;
    min-width: 0;
  }
  /* под плашкой, поверх страницы: открытый SQL и ошибка не сдвигают содержимое */
  .popup {
    position: absolute;
    top: 100%;
    left: 0;
    z-index: 20;
    width: min(800px, 70vw);
    max-height: 60vh;
    overflow: auto;
    margin-top: 4px;
    border: 1px solid #e0b860;
    background: #fff8e6;
    border-radius: 6px;
    padding: 8px 12px;
    font-size: var(--font-large);
    box-shadow: 0 6px 16px rgb(0 0 0 / 0.12);
  }
  .sql + .sql {
    margin-top: 6px;
    padding-top: 6px;
    border-top: 1px dashed #e0b860;
  }
  .label {
    font-size: var(--font-small);
    font-weight: 600;
    letter-spacing: 0.05em;
    color: #8a6d1f;
  }
  pre {
    white-space: pre-wrap;
    font-size: var(--font-small);
    margin: 2px 0 0;
  }
  .error {
    color: var(--danger);
  }
</style>
