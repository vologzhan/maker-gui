<script lang="ts">
  import { createAttribute, deleteAttribute, updateAttribute, type Attribute, type Entity } from '../api'
  import {
    defaultByKind,
    formErrors,
    isFk,
    KIND_LABELS,
    KINDS,
    PK_KINDS,
    sameForm,
    toData,
    toForm,
    typeDb,
    type AttrForm,
  } from '../attribute'
  import { run } from '../notify.svelte'

  let {
    entityId,
    attribute,
    initial,
    entities,
    onchanged,
    oncancel,
  }: {
    entityId: string
    /** существующая колонка; без неё строка — новая */
    attribute?: Attribute
    /** начальное состояние новой строки */
    initial?: AttrForm
    entities: Entity[]
    onchanged: () => void
    oncancel?: () => void
  } = $props()

  const clone = (f: AttrForm): AttrForm => ({ ...f })

  // base — последнее сохранённое состояние; при перезагрузке списка черновик
  // сбрасывается, только если колонка действительно изменилась на сервере
  // svelte-ignore state_referenced_locally
  const start = attribute ? toForm(attribute) : clone(initial!)
  let base = $state(start)
  let draft = $state(clone(start))
  let busy = $state(false)

  $effect(() => {
    if (!attribute) return
    const next = toForm(attribute)
    if (!sameForm(next, base)) {
      base = next
      draft = clone(next)
    }
  })

  const isNew = $derived(!attribute)
  const dirty = $derived(isNew || !sameForm(draft, base))
  const errors = $derived(formErrors(draft))
  const valid = $derived(Object.keys(errors).length === 0)
  const kinds = $derived(draft.primaryKey ? PK_KINDS : KINDS)
  const fkTargets = $derived(entities.filter((e) => e.id !== entityId))

  async function save() {
    if (!valid || busy) return
    busy = true
    const data = toData(draft, entities)
    const ok = attribute
      ? await run(() => updateAttribute(attribute.id, data), `Колонка ${data.name_db} сохранена`)
      : await run(() => createAttribute(entityId, data), `Колонка ${data.name_db} добавлена`)
    busy = false
    if (ok) onchanged()
  }

  async function remove() {
    if (!attribute) return oncancel?.()
    if (!confirm(`Удалить колонку ${attribute.name_db}?`)) return
    busy = true
    if (await run(() => deleteAttribute(attribute.id), `Колонка ${attribute.name_db} удалена`)) onchanged()
    busy = false
  }

  function cancel() {
    if (isNew) oncancel?.()
    else draft = clone(base)
  }

  function onPkChange() {
    if (draft.primaryKey) {
      draft.nullable = false
      if (!PK_KINDS.includes(draft.kind)) draft.kind = 'serial'
    }
  }

  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter') save()
    if (e.key === 'Escape') cancel()
  }
</script>

<tr class:dirty class:new={isNew} onkeydown={onKeydown}>
  <td>
    <input bind:value={draft.nameDb} placeholder="column_name" class:invalid={errors.nameDb} title={errors.nameDb ?? ''} />
  </td>
  <td>
    <div class="type">
    <select bind:value={draft.kind} class:invalid={errors.kind} title={errors.kind ?? ''}>
      {#each kinds as k}
        <option value={k}>{KIND_LABELS[k]}</option>
      {/each}
    </select>
    {#if draft.kind === 'string'}
      <input type="number" min="0" bind:value={draft.length} class="len" title="Длина varchar, 0 — text" />
    {:else if draft.kind === 'custom'}
      <input bind:value={draft.customType} placeholder="numeric(10,2)" class:invalid={errors.customType} class="custom" />
    {:else if isFk(draft.kind)}
      <select bind:value={draft.fkTable} class:invalid={errors.fkTable} title={errors.fkTable ?? ''}>
        <option value="" disabled>таблица…</option>
        {#each fkTargets as e (e.id)}
          <option value={e.name_db}>{e.name_db}</option>
        {/each}
      </select>
    {/if}
    <span class="db muted" title="type_db">{typeDb(draft, entities) || '—'}</span>
    </div>
  </td>
  <td class="center">
    <input type="checkbox" bind:checked={draft.primaryKey} onchange={onPkChange} title="Первичный ключ" />
  </td>
  <td class="center">
    <input type="checkbox" bind:checked={draft.nullable} disabled={draft.primaryKey} title="NULL" />
  </td>
  <td>
    <div class="default">
      <input bind:value={draft.default} placeholder="нет" />
      <button class="btn icon" onclick={() => (draft.default = defaultByKind(draft))} title="Значение по типу">↺</button>
    </div>
  </td>
  <td class="actions">
    {#if dirty}
      <button class="btn primary" onclick={save} disabled={!valid || busy}>{isNew ? 'Добавить' : 'Сохранить'}</button>
      <button class="btn" onclick={cancel} disabled={busy}>Отмена</button>
    {/if}
    {#if !isNew}
      <button class="btn danger icon" onclick={remove} disabled={busy} title="Удалить колонку">✕</button>
    {/if}
  </td>
</tr>

<style>
  tr.dirty td {
    background: var(--bg-dirty);
  }
  .type {
    display: flex;
    gap: 6px;
    align-items: center;
  }
  .len {
    width: 70px;
  }
  .custom {
    width: 130px;
  }
  .db {
    font-family: var(--mono);
    font-size: 12px;
    white-space: nowrap;
  }
  .default {
    display: flex;
    gap: 4px;
  }
  .default input {
    width: 140px;
  }
  .center {
    text-align: center;
  }
  .actions {
    white-space: nowrap;
    text-align: right;
  }
</style>
