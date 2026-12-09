<script lang="ts">
  import { createController, listControllers, type Controller, type Service } from '../api'
  import { nameError } from '../names'
  import { run } from '../notify.svelte'
  import ControllerCard from './ControllerCard.svelte'

  let { service }: { service: Service } = $props()

  const serviceId = $derived(service.id)

  let controllers = $state<Controller[] | null>(null)
  let error = $state<string | null>(null)
  let name = $state('')
  let busy = $state(false)

  const nameErr = $derived(nameError(name))

  async function load() {
    try {
      controllers = await listControllers(serviceId)
      error = null
    } catch (e) {
      error = (e as Error).message
    }
  }

  $effect(() => {
    void serviceId
    controllers = null
    load()
  })

  async function create() {
    if (nameErr || busy) return
    busy = true
    const ok = await run(() => createController(serviceId, name), `Контроллер ${name} создан`)
    busy = false
    if (ok) {
      name = ''
      await load()
    }
  }
</script>

<div class="view">
  {#if service.read_only}
    <p class="card muted readonly">
      Исходники самого maker-gui прочитаны по шаблонам <code>templates/{service.template}</code> — только просмотр.
      Чтобы изменять их из интерфейса, запустите maker-gui с <code>MAKER_SELF_EDIT=1</code>.
    </p>
  {:else}
  <form
    class="card inline create"
    onsubmit={(e) => {
      e.preventDefault()
      create()
    }}
  >
    <strong>Новый контроллер</strong>
    <input bind:value={name} placeholder="controller_name" class:invalid={name && nameErr} title={nameErr ?? ''} />
    <button class="btn primary" disabled={busy || !!nameErr}>Создать</button>
    <span class="muted hint">Тело endpoint и поля request/response пишутся в коде сервиса — движок их сохраняет.</span>
  </form>
  {/if}

  {#if error}
    <p class="error">Не удалось загрузить контроллеры: {error}</p>
  {:else if controllers === null}
    <p class="muted">Загрузка…</p>
  {:else if controllers.length === 0}
    <p class="muted">Контроллеров пока нет</p>
  {:else}
    {#each controllers as controller (controller.id)}
      <ControllerCard {service} {controller} onchanged={load} />
    {/each}
  {/if}
</div>

<style>
  .hint {
    font-size: 12px;
  }
  .readonly {
    margin: 0 0 16px;
  }
</style>
