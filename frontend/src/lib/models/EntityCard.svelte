<script lang="ts">
  import { deleteEntity, updateEntity, type Entity } from '../api'
  import { emptyForm, presets, type AttrForm } from '../attribute'
  import { nameError } from '../names'
  import { run } from '../notify.svelte'
  import AttributeRow from './AttributeRow.svelte'

  let { entity, entities, onchanged }: { entity: Entity; entities: Entity[]; onchanged: () => void } = $props()

  // svelte-ignore state_referenced_locally
  let nameDb = $state(entity.name_db)
  // svelte-ignore state_referenced_locally
  let namePlural = $state(entity.name_plural)
  let busy = $state(false)

  // черновик имени сбрасывается, только если имя изменилось на сервере
  // svelte-ignore state_referenced_locally
  let base = { nameDb: entity.name_db, namePlural: entity.name_plural }
  $effect(() => {
    if (entity.name_db !== base.nameDb || entity.name_plural !== base.namePlural) {
      base = { nameDb: entity.name_db, namePlural: entity.name_plural }
      nameDb = base.nameDb
      namePlural = base.namePlural
    }
  })

  // новые, ещё не сохранённые строки
  let drafts = $state<{ key: number; form: AttrForm }[]>([])
  let seq = 0

  const dirty = $derived(nameDb !== entity.name_db || namePlural !== entity.name_plural)
  const errors = $derived({ nameDb: nameError(nameDb), namePlural: nameError(namePlural) })
  const hasPk = $derived(entity.attributes.some((a) => a.primary_key))
  const quick = $derived(
    presets(
      [...entity.attributes.map((a) => a.name_db), ...drafts.map((d) => d.form.nameDb)],
      hasPk || drafts.some((d) => d.form.primaryKey),
    ),
  )

  function addDraft(form: AttrForm = emptyForm()) {
    drafts.push({ key: ++seq, form })
  }

  function dropDraft(key: number) {
    drafts = drafts.filter((d) => d.key !== key)
  }

  async function save() {
    if (errors.nameDb || errors.namePlural) return
    busy = true
    if (await run(() => updateEntity(entity.id, nameDb, namePlural), `Таблица ${nameDb} сохранена`)) onchanged()
    busy = false
  }

  async function remove() {
    if (!confirm(`Удалить таблицу ${entity.name_db} вместе с моделью, dto и репозиторием?`)) return
    busy = true
    if (await run(() => deleteEntity(entity.id), `Таблица ${entity.name_db} удалена`)) onchanged()
    busy = false
  }
</script>

<article class="card">
  <header>
    <form
      class="inline"
      onsubmit={(e) => {
        e.preventDefault()
        save()
      }}
    >
      <input class="title" bind:value={nameDb} class:invalid={errors.nameDb} title={errors.nameDb ?? 'name_db'} />
      <label class="inline muted">
        мн. ч.
        <input bind:value={namePlural} class:invalid={errors.namePlural} title={errors.namePlural ?? 'name_plural'} />
      </label>
      {#if dirty}
        <button class="btn primary" disabled={busy || !!errors.nameDb || !!errors.namePlural}>Сохранить</button>
        <button
          type="button"
          class="btn"
          onclick={() => {
            nameDb = entity.name_db
            namePlural = entity.name_plural
          }}>Отмена</button
        >
      {/if}
    </form>
    <button class="btn danger" onclick={remove} disabled={busy}>Удалить таблицу</button>
  </header>

  <table class="grid">
    <thead>
      <tr>
        <th>Колонка</th>
        <th>Тип</th>
        <th title="Первичный ключ">PK</th>
        <th title="NULL">Null</th>
        <th>Default</th>
        <th></th>
      </tr>
    </thead>
    <tbody>
      {#each entity.attributes as attr (attr.id)}
        <AttributeRow entityId={entity.id} attribute={attr} {entities} {onchanged} />
      {/each}
      {#each drafts as d (d.key)}
        <AttributeRow
          entityId={entity.id}
          initial={d.form}
          {entities}
          onchanged={() => {
            dropDraft(d.key)
            onchanged()
          }}
          oncancel={() => dropDraft(d.key)}
        />
      {/each}
      {#if entity.attributes.length === 0 && drafts.length === 0}
        <tr><td colspan="6" class="muted">Колонок нет</td></tr>
      {/if}
    </tbody>
  </table>

  <footer class="inline">
    <button class="btn" onclick={() => addDraft()}>+ Колонка</button>
    {#each quick as p (p.label)}
      <button class="btn ghost" onclick={() => addDraft({ ...p.form })}>+ {p.label}</button>
    {/each}
  </footer>
</article>

<style>
  header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    margin-bottom: 10px;
  }
  .title {
    font-weight: 600;
    font-size: 15px;
  }
  footer {
    margin-top: 10px;
    flex-wrap: wrap;
  }
</style>
