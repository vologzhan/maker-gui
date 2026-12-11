<script lang="ts">
  import { service } from '../../api/controller/service'
  import type { ServiceContainers } from '../../api/response/service'
  import { composeErrorText, composeVisible } from './compose'
  import ComposeActions from './ComposeActions.svelte'
  import SectionHeader from './SectionHeader.svelte'

  let { id }: { id: string } = $props()

  let status = $state<ServiceContainers | null>(null)
  let failed = $state(false)
  let busy = $state(false)
  let error = $state('')

  async function load(serviceId: string) {
    error = ''
    try {
      const resp = await service.containers({ id: serviceId })
      if (serviceId !== id) return
      status = resp
      failed = false
    } catch (e) {
      if (serviceId !== id) return
      status = null
      failed = true
      error = composeErrorText(e)
    }
  }

  /** Общий код up и down: выполнить команду, затем перечитать список (FAQ 7). */
  async function run(command: (serviceId: string) => Promise<unknown>) {
    busy = true
    error = ''
    try {
      await command(id)
      await load(id)
    } catch (e) {
      error = composeErrorText(e)
    } finally {
      busy = false
    }
  }

  $effect(() => {
    const current = id
    status = null
    failed = false
    void load(current)
  })
</script>

{#if composeVisible(status, failed)}
  <div class="compose">
    <SectionHeader level="h3" heading="Контейнеры" />
    <ComposeActions
      {busy}
      onup={() => run((serviceId) => service.composeUp({ id: serviceId }))}
      ondown={() => run((serviceId) => service.composeDown({ id: serviceId }))}
      onreload={() => load(id)}
    />
    {#if status && status.containers.length > 0}
      <ul>
        {#each status.containers as c (c.name)}
          <li>{c.name} · {c.status}{c.ports ? ` · ${c.ports}` : ''}</li>
        {/each}
      </ul>
    {:else if status}
      <p class="hint">Контейнеров нет</p>
    {/if}
    {#if error}
      <pre class="error" role="alert">{error}</pre>
    {/if}
  </div>
{/if}

<style>
  .compose {
    margin: 8px 0 12px;
    font-size: var(--font-large);
  }
  pre {
    white-space: pre-wrap;
    font-size: var(--font-small);
  }
  .error {
    color: var(--danger);
  }
</style>
