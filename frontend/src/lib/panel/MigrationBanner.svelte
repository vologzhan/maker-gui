<script lang="ts">
  import { applyMigration, migrationOf, serviceNodeOf } from '../migration'
  import { migrationErrors } from '../migrationErrors.svelte'
  import type { TreeNode } from '../tree'

  let { node }: { node: TreeNode } = $props()

  const serviceNode = $derived(serviceNodeOf(node))
  const migration = $derived(migrationOf(node))
  const error = $derived(serviceNode ? migrationErrors[serviceNode.id] : undefined)
  let open = $state(false)
</script>

{#if serviceNode && (migration || error)}
  <div class="banner">
    {#if migration}
      <div class="row">
        <span>Непримененная миграция {migration.name}</span>
        <button onclick={() => applyMigration(serviceNode)}>Применить</button>
        <button class="link" onclick={() => (open = !open)}>{open ? 'Скрыть SQL' : 'Показать SQL'}</button>
      </div>
      {#if open}
        <pre>{migration.up}</pre>
        <pre>{migration.down}</pre>
      {/if}
    {/if}
    {#if error}
      <pre class="error" role="alert">{error}</pre>
    {/if}
  </div>
{/if}

<style>
  .banner {
    border: 1px solid #e0b860;
    background: #fff8e6;
    border-radius: 6px;
    padding: 8px 12px;
    margin-bottom: 12px;
    font-size: 14px;
  }
  .row {
    display: flex;
    gap: 8px;
    align-items: center;
  }
  pre {
    white-space: pre-wrap;
    font-size: 12px;
    margin: 6px 0 0;
  }
  .error {
    color: #a33;
  }
  .link {
    border: none;
    background: none;
    color: var(--accent, #4a7bd0);
    cursor: pointer;
    padding: 0;
  }
</style>
