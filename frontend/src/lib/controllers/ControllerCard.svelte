<script lang="ts">
  import { controllerDir, deleteController, updateController, type Controller, type Service } from '../api'
  import { kebab, nameError } from '../names'
  import { run } from '../notify.svelte'
  import EndpointRow from './EndpointRow.svelte'

  let { service, controller, onchanged }: { service: Service; controller: Controller; onchanged: () => void } =
    $props()

  const readOnly = $derived(service.read_only)

  // svelte-ignore state_referenced_locally
  let base = controller.name
  // svelte-ignore state_referenced_locally
  let name = $state(controller.name)
  let busy = $state(false)

  $effect(() => {
    if (controller.name !== base) {
      base = controller.name
      name = base
    }
  })

  let drafts = $state<number[]>([])
  let seq = 0

  const dirty = $derived(name !== controller.name)
  const error = $derived(nameError(name))

  async function save() {
    if (error || busy) return
    busy = true
    if (await run(() => updateController(controller.id, name), `Контроллер ${name} сохранён`)) onchanged()
    busy = false
  }

  async function remove() {
    if (!confirm(`Удалить контроллер ${controller.name} со всеми endpoint, их кодом и типами request/response?`)) return
    busy = true
    if (await run(() => deleteController(controller.id), `Контроллер ${controller.name} удалён`)) onchanged()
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
      {#if readOnly}
        <strong class="title">{controller.name}</strong>
      {:else}
        <input class="title" bind:value={name} class:invalid={error} title={error ?? 'Имя контроллера'} />
      {/if}
      <span class="muted mono">{controllerDir(service)}/{kebab(controller.name)}/</span>
      <span class="mono path">{controller.path}</span>
      {#if dirty && !readOnly}
        <button class="btn primary" disabled={busy || !!error}>Сохранить</button>
        <button type="button" class="btn" onclick={() => (name = controller.name)}>Отмена</button>
      {/if}
    </form>
    {#if !readOnly}
      <button class="btn danger" onclick={remove} disabled={busy}>Удалить контроллер</button>
    {/if}
  </header>

  <table class="grid">
    <thead>
      <tr>
        <th>Метод</th>
        <th>Endpoint</th>
        {#if service.route_paths && !readOnly}
          <th>Путь</th>
        {/if}
        <th>Адрес</th>
        <th>Типы</th>
        <th></th>
      </tr>
    </thead>
    <tbody>
      {#each controller.endpoints as ep (ep.id)}
        <EndpointRow {service} {controller} endpoint={ep} {onchanged} />
      {/each}
      {#each drafts as key (key)}
        <EndpointRow
          {service}
          {controller}
          onchanged={() => {
            drafts = drafts.filter((k) => k !== key)
            onchanged()
          }}
          oncancel={() => (drafts = drafts.filter((k) => k !== key))}
        />
      {/each}
      {#if controller.endpoints.length === 0 && drafts.length === 0}
        <tr><td colspan="6" class="muted">Endpoint-ов нет</td></tr>
      {/if}
    </tbody>
  </table>

  {#if !readOnly}
    <footer>
      <button class="btn" onclick={() => drafts.push(++seq)}>+ Endpoint</button>
    </footer>
  {/if}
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
  .mono {
    font-family: var(--mono);
    font-size: 12px;
  }
  .path {
    color: var(--fg-muted);
    border: 1px solid var(--border);
    border-radius: 4px;
    padding: 1px 6px;
  }
  footer {
    margin-top: 10px;
  }
</style>
