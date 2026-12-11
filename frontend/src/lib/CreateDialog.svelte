<script lang="ts">
  import Modal from './Modal.svelte'
  import { untrack } from 'svelte'
  import { submitCreate } from './actions'
  import { createTitle, emptyValues, isReady, linkTableOptions, withName, type CreateRequest } from './createDialog'
  import { HTTP_METHODS } from './panel/requests'
  import { errorText } from './toasts.svelte'

  /**
   * Окно создания контроллера, endpoint, таблицы и связки m2m (TASK 3, №4, №16, №18).
   * Ошибка бэкенда — в окне, введённое сохраняется (№7).
   */
  let { request, onclose }: { request: CreateRequest; onclose: () => void } = $props()

  const kind = $derived(request.kind)
  const options = $derived(request.kind === 'm2m' ? linkTableOptions(request.anchor) : [])
  const templates = $derived(request.kind === 'service' ? request.templates : [])
  let values = $state(untrack(() => emptyValues(request.kind === 'service' ? request.templates : [])))
  let error = $state('')
  let busy = $state(false)
  const ready = $derived(!busy && isReady(kind, values))

  async function submit() {
    if (!ready) return
    busy = true
    error = ''
    try {
      await submitCreate(request, $state.snapshot(values))
    } catch (failure) {
      error = errorText(failure)
    } finally {
      busy = false
    }
  }
</script>

{#snippet choices()}
  <option value="" disabled>— выберите —</option>
  {#each options as name (name)}
    <option value={name}>{name}</option>
  {/each}
{/snippet}

{#snippet fields()}
  {#if kind === 'm2m'}
    <p>Выберите две таблицы: связка получит FK-колонки на них.</p>
  {/if}
  <label>
    Имя
    <input bind:value={() => values.name, (name) => (values = withName(kind, values, name))} />
  </label>
  {#if kind === 'service'}
    <label>
      Шаблон
      <select bind:value={values.template}>
        {#each templates as template (template)}
          <option value={template}>{template}</option>
        {/each}
      </select>
    </label>
  {/if}
  {#if kind === 'endpoint'}
    <label>
      Метод
      <select bind:value={values.method}>
        {#each HTTP_METHODS as method (method)}
          <option value={method}>{method}</option>
        {/each}
      </select>
    </label>
  {/if}
  {#if kind === 'controller' || kind === 'endpoint'}
    <label>
      Путь
      <input bind:value={values.path} />
    </label>
  {/if}
  {#if kind === 'm2m'}
    <label>
      Первая таблица
      <select bind:value={values.links[0]}>{@render choices()}</select>
    </label>
    <label>
      Вторая таблица
      <select bind:value={values.links[1]}>{@render choices()}</select>
    </label>
  {/if}
{/snippet}

<Modal title={createTitle(kind)} {error} {ready} confirmLabel="Создать" onconfirm={submit} oncancel={onclose} children={fields} />

<style>
  p {
    margin: 0 0 12px;
  }
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin-bottom: 12px;
    font-size: 13px;
  }
  input,
  select {
    font: inherit;
    padding: 4px 6px;
  }
</style>
