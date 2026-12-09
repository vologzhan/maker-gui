<script lang="ts">
  import { createService, serviceKey, serviceLabel, type Service } from './api'
  import { nameError } from './names'
  import { run } from './notify.svelte'

  let {
    services,
    selected,
    onselect,
    oncreated,
  }: {
    services: Service[]
    selected: string | null
    /** выбранный сервис: serviceKey */
    onselect: (key: string) => void
    oncreated: (name: string) => void
  } = $props()

  const GROUP_LABELS: Record<string, string> = { go: 'Сервисы', maker: 'maker-gui (шаблоны maker)' }

  const groups = $derived(
    [...new Set(services.map((s) => s.template))].map((template) => ({
      template,
      label: GROUP_LABELS[template] ?? template,
      services: services.filter((s) => s.template === template),
    })),
  )

  let creating = $state(false)
  let name = $state('')
  const error = $derived(nameError(name))

  async function create() {
    if (error) return
    if (await run(() => createService(name), `Сервис ${name}-service создан`)) {
      oncreated(name)
      name = ''
      creating = false
    }
  }
</script>

<div class="picker">
  {#if creating}
    <form
      class="inline"
      onsubmit={(e) => {
        e.preventDefault()
        create()
      }}
    >
      <input bind:value={name} placeholder="имя_сервиса" aria-label="Имя сервиса" class:invalid={name && error} />
      <span class="muted">-service</span>
      <button class="btn primary" disabled={!!error}>Создать</button>
      <button type="button" class="btn" onclick={() => (creating = false)}>Отмена</button>
    </form>
  {:else}
    <label class="inline">
      <span class="muted">Сервис</span>
      <select value={selected ?? ''} onchange={(e) => onselect(e.currentTarget.value)} disabled={services.length === 0}>
        {#if services.length === 0}
          <option value="">нет сервисов</option>
        {/if}
        {#each groups as group (group.template)}
          <optgroup label={group.label}>
            {#each group.services as s (s.id)}
              <option value={serviceKey(s)}>{serviceLabel(s)}</option>
            {/each}
          </optgroup>
        {/each}
      </select>
    </label>
    <button class="btn" onclick={() => (creating = true)}>+ Сервис</button>
  {/if}
</div>

<style>
  .picker {
    display: flex;
    align-items: center;
    gap: 8px;
  }
</style>
