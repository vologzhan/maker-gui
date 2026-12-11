<script lang="ts">
  import { TEXT } from '../dictionary'
  import { applyMigration, migrationOf, serviceNodeOf } from '../migration'
  import { migrationErrors } from '../migrationErrors.svelte'
  import type { TreeNode } from '../tree'
  import ToggleLink from './ToggleLink.svelte'

  let { node }: { node: TreeNode } = $props()

  const serviceNode = $derived(serviceNodeOf(node))
  const migration = $derived(migrationOf(node))
  const error = $derived(serviceNode ? migrationErrors[serviceNode.id] : undefined)
  let shown = $state<'sql' | 'error' | null>(null)
  const toggle = (what: 'sql' | 'error') => (shown = shown === what ? null : what)

  async function apply(service: TreeNode) {
    if (!(await applyMigration(service))) shown = 'error'
  }
</script>

{#if serviceNode && (migration || error)}
  <div class="migration">
    <div class="banner">
      {#if migration}
        <span class="name">{TEXT.pendingMigration(migration.name)}</span>
        <button onclick={() => apply(serviceNode)}>{TEXT.apply}</button>
        <ToggleLink open={shown === 'sql'} showText={TEXT.showSql} hideText={TEXT.hideSql} onclick={() => toggle('sql')} />
      {:else}
        <span class="failed">{TEXT.migrationFailed}</span>
      {/if}
      {#if error}
        <ToggleLink open={shown === 'error'} showText={TEXT.showError} hideText={TEXT.hideError} danger onclick={() => toggle('error')} />
      {/if}
    </div>
    {#if (migration && shown === 'sql') || (error && shown === 'error')}
      <div class="popup">
        {#if migration && shown === 'sql'}
          <div class="sql">
            <span class="label">{TEXT.migrationUp}</span>
            <pre>{migration.up}</pre>
          </div>
          <div class="sql">
            <span class="label">{TEXT.migrationDown}</span>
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
  .banner {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    border: 1px solid var(--migration-border);
    background: var(--migration-bg);
    border-radius: 6px;
    padding: 2px 10px;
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
  .popup {
    position: absolute;
    top: 100%;
    left: 0;
    z-index: 20;
    width: var(--popup-width);
    max-height: var(--popup-max-height);
    overflow: auto;
    margin-top: 4px;
    border: 1px solid var(--migration-border);
    background: var(--migration-bg);
    border-radius: 6px;
    padding: 8px 12px;
    font-size: var(--font-large);
    box-shadow: var(--shadow-popup);
  }
  .sql + .sql {
    margin-top: 6px;
    padding-top: 6px;
    border-top: 1px dashed var(--migration-border);
  }
  .label {
    font-size: var(--font-small);
    font-weight: 600;
    letter-spacing: 0.05em;
    color: var(--migration-label);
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
