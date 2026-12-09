<script lang="ts">
  import { createAttribute, createEntity, listEntities, type Entity } from '../api'
  import { emptyForm, toData } from '../attribute'
  import { nameError, pluralize } from '../names'
  import { run } from '../notify.svelte'
  import EntityCard from './EntityCard.svelte'

  let { serviceId }: { serviceId: string } = $props()

  let entities = $state<Entity[] | null>(null)
  let error = $state<string | null>(null)

  let nameDb = $state('')
  let namePlural = $state('')
  let pluralTouched = $state(false)
  let withId = $state(true)
  let busy = $state(false)

  const errors = $derived({ nameDb: nameError(nameDb), namePlural: nameError(namePlural) })

  async function load() {
    try {
      entities = await listEntities(serviceId)
      error = null
    } catch (e) {
      error = (e as Error).message
    }
  }

  $effect(() => {
    void serviceId
    entities = null
    load()
  })

  $effect(() => {
    if (!pluralTouched) namePlural = pluralize(nameDb)
  })

  async function create() {
    if (errors.nameDb || errors.namePlural || busy) return
    busy = true
    const ok = await run(async () => {
      const id = await createEntity(serviceId, nameDb, namePlural)
      if (withId) {
        await createAttribute(id, toData({ ...emptyForm(), nameDb: 'id', kind: 'serial', primaryKey: true }, []))
      }
    }, `Таблица ${nameDb} создана`)
    busy = false
    if (ok) {
      nameDb = ''
      pluralTouched = false
      await load()
    }
  }
</script>

<div class="view">
  <form
    class="card inline create"
    onsubmit={(e) => {
      e.preventDefault()
      create()
    }}
  >
    <strong>Новая таблица</strong>
    <input bind:value={nameDb} placeholder="name_db" class:invalid={nameDb && errors.nameDb} title={errors.nameDb ?? ''} />
    <input
      bind:value={namePlural}
      oninput={() => (pluralTouched = true)}
      placeholder="name_plural"
      class:invalid={namePlural && errors.namePlural}
      title={errors.namePlural ?? ''}
    />
    <label class="inline muted"><input type="checkbox" bind:checked={withId} /> id serial</label>
    <button class="btn primary" disabled={busy || !!errors.nameDb || !!errors.namePlural}>Создать</button>
  </form>

  {#if error}
    <p class="error">Не удалось загрузить таблицы: {error}</p>
  {:else if entities === null}
    <p class="muted">Загрузка…</p>
  {:else if entities.length === 0}
    <p class="muted">Таблиц пока нет</p>
  {:else}
    {#each entities as entity (entity.id)}
      <EntityCard {entity} {entities} onchanged={load} />
    {/each}
  {/if}
</div>
