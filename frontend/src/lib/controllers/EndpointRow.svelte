<script lang="ts">
  import {
    controllerDir,
    createEndpoint,
    deleteEndpoint,
    HTTP_METHODS,
    serviceTemplateRoot,
    updateEndpoint,
    type Controller,
    type Endpoint,
    type Service,
  } from '../api'
  import { kebab, nameError, pascal, pathError } from '../names'
  import { navigate } from '../router.svelte'
  import { run } from '../notify.svelte'

  let {
    service,
    controller,
    endpoint,
    onchanged,
    oncancel,
  }: {
    service: Service
    controller: Controller
    /** существующий endpoint; без него строка — новая */
    endpoint?: Endpoint
    onchanged: () => void
    oncancel?: () => void
  } = $props()

  // svelte-ignore state_referenced_locally
  const start = { name: endpoint?.name ?? '', method: endpoint?.method ?? 'GET', path: endpoint?.path ?? '' }
  let base = $state(start)
  let name = $state(start.name)
  let method = $state(start.method)
  let path = $state(start.path)
  let busy = $state(false)

  $effect(() => {
    if (!endpoint) return
    if (endpoint.name !== base.name || endpoint.method !== base.method || endpoint.path !== base.path) {
      base = { name: endpoint.name, method: endpoint.method, path: endpoint.path }
      name = base.name
      method = base.method
      path = base.path
    }
  })

  const readOnly = $derived(service.read_only)
  const isNew = $derived(!endpoint)
  const dirty = $derived(isNew || name !== base.name || method !== base.method || path !== base.path)
  const error = $derived(nameError(name) ?? (service.route_paths ? pathError(path) : null))
  const fullPath = $derived(
    service.route_paths ? controller.path + path : `${controller.path}/${name ? kebab(name) : '…'}`,
  )
  // в общих пакетах request/response тип называется по endpoint, иначе — с префиксом контроллера
  const typeName = $derived(name ? (service.shared_types ? '' : pascal(controller.name)) + pascal(name) : '')

  async function save() {
    if (error || busy) return
    busy = true
    const ok = endpoint
      ? await run(() => updateEndpoint(endpoint.id, name, method, path), `Endpoint ${name} сохранён`)
      : await run(() => createEndpoint(controller.id, name, method, path), `Endpoint ${name} добавлен`)
    busy = false
    if (ok) onchanged()
  }

  async function remove() {
    if (!endpoint) return oncancel?.()
    if (!confirm(`Удалить endpoint ${endpoint.name} вместе с его файлом и типами request/response?`)) return
    busy = true
    if (await run(() => deleteEndpoint(endpoint.id), `Endpoint ${endpoint.name} удалён`)) onchanged()
    busy = false
  }

  function cancel() {
    if (isNew) return oncancel?.()
    name = base.name
    method = base.method
    path = base.path
  }

  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter') save()
    if (e.key === 'Escape') cancel()
  }
</script>

<tr class:dirty={dirty && !readOnly} onkeydown={onKeydown}>
  <td>
    {#if readOnly}
      <span class="method {method.toLowerCase()}">{method}</span>
    {:else}
      <select bind:value={method} class="method {method.toLowerCase()}">
        {#each HTTP_METHODS as m}
          <option value={m}>{m}</option>
        {/each}
      </select>
    {/if}
  </td>
  <td>
    {#if readOnly}
      <span class="mono">{name}</span>
    {:else}
      <input
        bind:value={name}
        placeholder="endpoint_name"
        class:invalid={name && nameError(name)}
        title={nameError(name) ?? ''}
      />
    {/if}
  </td>
  {#if service.route_paths && !readOnly}
    <td>
      <input
        class="mono"
        bind:value={path}
        placeholder="/items/:id"
        class:invalid={pathError(path)}
        title={pathError(path) ?? `${controller.path}${path}`}
      />
    </td>
  {/if}
  <td class="mono muted">{fullPath || '/'}</td>
  <td class="mono muted">
    {#if typeName && !nameError(name)}
      request.{typeName}
      <!-- тип ответа известен, только пока код следует шаблону (набор go);
           в maker-gui у endpoint свой тип ответа, например response.Success -->
      {#if service.shared_types || !endpoint}→ response.{typeName}{/if}
    {/if}
  </td>
  <td class="actions">
    {#if dirty && !readOnly}
      <button class="btn primary" onclick={save} disabled={!!error || busy}>{isNew ? 'Добавить' : 'Сохранить'}</button>
      <button class="btn" onclick={cancel} disabled={busy}>Отмена</button>
    {/if}
    {#if !isNew}
      <button
        class="btn ghost icon"
        title="Шаблон endpoint"
        onclick={() =>
          navigate(
            'templates',
            `${serviceTemplateRoot(service)}/${controllerDir(service)}/{!controller-name}/{endpoint-name}.go`,
          )}>{'{}'}</button
      >
      {#if !readOnly}
        <button class="btn danger icon" onclick={remove} disabled={busy} title="Удалить endpoint">✕</button>
      {/if}
    {/if}
  </td>
</tr>

<style>
  tr.dirty td {
    background: var(--bg-dirty);
  }
  .mono {
    font-family: var(--mono);
    font-size: 12px;
    white-space: nowrap;
  }
  .actions {
    white-space: nowrap;
    text-align: right;
  }
  .method {
    font-family: var(--mono);
    font-weight: 600;
  }
  .method.get {
    color: #7ee787;
  }
  .method.post {
    color: #ffa657;
  }
  .method.put,
  .method.patch {
    color: #79c0ff;
  }
  .method.delete {
    color: #ff7b72;
  }
</style>
