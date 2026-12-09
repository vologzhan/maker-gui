<script lang="ts">
  import { onMount } from 'svelte'
  import { listServices, reloadSources, serviceKey, type Service } from './lib/api'
  import { navigate, route, type Tab } from './lib/router.svelte'
  import { run, sources } from './lib/notify.svelte'
  import ServicePicker from './lib/ServicePicker.svelte'
  import ModelsView from './lib/models/ModelsView.svelte'
  import ControllersView from './lib/controllers/ControllersView.svelte'
  import TemplatesView from './lib/templates/TemplatesView.svelte'
  import Toasts from './lib/Toasts.svelte'

  const STORAGE_KEY = 'maker.service'

  let services = $state<Service[] | null>(null)
  let servicesError = $state<string | null>(null)
  // ключ, а не id: id меняются, когда исходники перечитываются
  let selectedKey = $state<string | null>(localStorage.getItem(STORAGE_KEY))
  let reloading = $state(false)

  const service = $derived(services?.find((s) => serviceKey(s) === selectedKey))
  const set = $derived(service?.template ?? 'go')

  const tabs = $derived<{ id: Tab; label: string }[]>([
    ...(service && !service.entities ? [] : [{ id: 'models' as Tab, label: 'Модели БД' }]),
    { id: 'controllers', label: 'Контроллеры' },
    { id: 'templates', label: 'Шаблоны' },
  ])

  // в наборе шаблонов без моделей БД (maker) вкладка моделей не нужна
  $effect(() => {
    if (service && !service.entities && route.tab === 'models') navigate('controllers')
  })

  function select(key: string) {
    selectedKey = key
    localStorage.setItem(STORAGE_KEY, key)
  }

  async function loadServices(selectName?: string) {
    try {
      services = await listServices()
      servicesError = null
    } catch (e) {
      servicesError = (e as Error).message
      return
    }

    const byName = selectName ? services.find((s) => s.template === 'go' && s.name === selectName) : undefined
    if (byName) select(serviceKey(byName))
    else if (!services.some((s) => serviceKey(s) === selectedKey) && services.length > 0) select(serviceKey(services[0]))
  }

  async function reload() {
    reloading = true
    if (await run(reloadSources, 'Исходники перечитаны')) await loadServices()
    reloading = false
  }

  onMount(() => {
    loadServices()
  })

  // сервер перечитал исходники после конфликта записи: прежние id недействительны
  $effect(() => {
    if (sources.version > 0) loadServices()
  })
</script>

<div class="layout">
  <header>
    <h1>Maker</h1>
    <nav>
      {#each tabs as tab (tab.id)}
        <button class="tab" class:active={route.tab === tab.id} onclick={() => navigate(tab.id)}>{tab.label}</button>
      {/each}
    </nav>
    <div class="spacer"></div>
    {#if services}
      <ServicePicker
        {services}
        selected={selectedKey}
        onselect={select}
        oncreated={async (name) => {
          await loadServices(name)
          navigate('models')
        }}
      />
      <button class="btn" onclick={reload} disabled={reloading} title="Перечитать исходники с диска после правок в редакторе"
        >↻ Перечитать</button
      >
    {/if}
  </header>

  <main class:scroll={route.tab !== 'templates'}>
    {#if route.tab === 'templates'}
      {#key set}
        <TemplatesView {set} path={route.path} />
      {/key}
    {:else if servicesError}
      <p class="error pad">Не удалось загрузить сервисы: {servicesError}</p>
    {:else if services === null}
      <p class="muted pad">Загрузка…</p>
    {:else if !service}
      <p class="muted pad">Создайте сервис кнопкой «+ Сервис» справа вверху.</p>
    {:else if route.tab === 'models'}
      {#key service.id}
        <ModelsView serviceId={service.id} />
      {/key}
    {:else if route.tab === 'controllers'}
      {#key service.id}
        <ControllersView {service} />
      {/key}
    {/if}
  </main>
</div>

<Toasts />

<style>
  .layout {
    display: grid;
    grid-template-rows: auto 1fr;
    height: 100vh;
  }
  header {
    display: flex;
    align-items: center;
    gap: 20px;
    padding: 8px 16px;
    border-bottom: 1px solid var(--border);
    background: var(--bg-panel);
  }
  h1 {
    margin: 0;
    font-size: 16px;
    font-weight: 600;
  }
  nav {
    display: flex;
    gap: 4px;
  }
  .tab {
    border: 0;
    background: none;
    color: var(--fg-muted);
    font: inherit;
    padding: 6px 12px;
    border-radius: 6px;
    cursor: pointer;
  }
  .tab:hover {
    color: var(--fg);
    background: var(--bg-hover);
  }
  .tab.active {
    color: var(--fg);
    background: var(--bg-active);
  }
  .spacer {
    flex: 1;
  }
  main {
    min-height: 0;
    overflow: hidden;
  }
  main.scroll {
    overflow: auto;
  }
</style>
