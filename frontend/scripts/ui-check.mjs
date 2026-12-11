// @ts-check
// ui-check: поднимает dev-бекенд и vite на копии исходников во временной папке,
// заполняет её одинаковыми тестовыми данными и снимает скриншоты страниц (TASK 17).
// Запуск: node scripts/ui-check.mjs <папка для скриншотов>
// Уборка (docker compose down -v, остановка процессов, удаление временной папки)
// выполняется при успехе, ошибке и SIGINT/SIGTERM/SIGHUP.

import { spawn } from 'node:child_process'
import { randomUUID } from 'node:crypto'
import { createWriteStream, existsSync } from 'node:fs'
import { cp, mkdir, mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import { basename, dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright'

const REPO = resolve(dirname(fileURLToPath(import.meta.url)), '../..')
const PROJECTS = dirname(REPO)
/** Префикс имён тестовых сервисов: по нему видно и убирается всё, что создал скилл (FAQ 18). */
const PREFIX = 'uicheck-'
const READY_TIMEOUT = 180_000
const COMPOSE_TIMEOUT = 300_000
const VIEWPORT = { width: 1680, height: 1000 }

const log = (/** @type {string} */ msg) => console.log(`[ui-check] ${msg}`)

// ---------- уборка: один путь для успеха, ошибки и сигналов ----------

/** @type {{ tmp: string; procs: { name: string; child: import('node:child_process').ChildProcess; logFile: string }[]; browser: import('playwright').Browser | null; failed: boolean }} */
const state = { tmp: '', procs: [], browser: null, failed: false }
/** @type {Promise<void> | null} */
let cleaning = null
/** Код выхода по сигналу: 130 (SIGINT) или 143; null — сигнала не было. */
/** @type {number | null} */
let signalCode = null

/** Уборка уже идёт (пришёл сигнал): дальше не запускать процессы и браузер. */
function checkAlive() {
  if (cleaning) throw new Error('прервано')
}

function cleanup() {
  cleaning ??= doCleanup()
  return cleaning
}

async function doCleanup() {
  log('уборка')
  if (state.browser) await state.browser.close().catch(() => {})
  if (state.failed) await printLogs()
  for (const p of state.procs) killGroup(p.child, 'SIGTERM')
  await Promise.all(state.procs.map((p) => waitExit(p.child, 5000)))
  for (const p of state.procs) killGroup(p.child, 'SIGKILL')
  if (state.tmp) {
    await composeDownAll(join(state.tmp, 'src'))
    await rm(state.tmp, { recursive: true, force: true })
  }
  log('уборка завершена')
}

/** docker compose down -v в каждой папке тестового сервиса с docker-compose.yaml. */
async function composeDownAll(/** @type {string} */ src) {
  const entries = await readdir(src).catch(() => /** @type {string[]} */ ([]))
  for (const name of entries) {
    const dir = join(src, name)
    if (!name.startsWith(PREFIX) || !existsSync(join(dir, 'docker-compose.yaml'))) continue
    const { code, output } = await composeDown(dir)
    if (code === 0) log(`docker compose down -v: ${name}`)
    else console.error(`[ui-check] docker compose down -v в ${dir} не удался (${code}):\n${output}`)
  }
}

/**
 * docker compose down -v в своей группе процессов: Ctrl+C в терминале шлёт SIGINT всей группе
 * ui-check и иначе прервал бы саму уборку.
 * @returns {Promise<{ code: number | null; output: string }>}
 */
function composeDown(/** @type {string} */ dir) {
  return new Promise((done) => {
    const child = spawn('docker', ['compose', 'down', '-v', '--remove-orphans'], { cwd: dir, detached: true, stdio: ['ignore', 'pipe', 'pipe'] })
    let output = ''
    child.stdout?.on('data', (d) => (output += d))
    child.stderr?.on('data', (d) => (output += d))
    const timer = setTimeout(() => killGroup(child, 'SIGKILL'), 120_000)
    child.once('error', (e) => {
      clearTimeout(timer)
      done({ code: null, output: String(e) })
    })
    child.once('close', (code) => {
      clearTimeout(timer)
      done({ code, output })
    })
  })
}

/** Сигнал всей группе процессов: make может завершиться раньше своих потомков (vite, бинарник go run). */
function killGroup(/** @type {import('node:child_process').ChildProcess} */ child, /** @type {NodeJS.Signals} */ sig) {
  if (child.pid === undefined) return
  try {
    process.kill(-child.pid, sig)
  } catch {
    // группа уже завершилась
  }
}

function waitExit(/** @type {import('node:child_process').ChildProcess} */ child, /** @type {number} */ ms) {
  if (child.exitCode !== null || child.signalCode !== null) return Promise.resolve()
  return new Promise((done) => {
    const timer = setTimeout(done, ms)
    child.once('exit', () => {
      clearTimeout(timer)
      done(undefined)
    })
  })
}

async function printLogs() {
  for (const p of state.procs) {
    const text = await readFile(p.logFile, 'utf8').catch(() => '')
    console.error(`[ui-check] --- последние строки ${p.name} ---\n${text.split('\n').slice(-30).join('\n')}`)
  }
}

for (const sig of /** @type {NodeJS.Signals[]} */ (['SIGINT', 'SIGTERM', 'SIGHUP'])) {
  process.on(sig, () => {
    log(`получен ${sig}`)
    signalCode ??= sig === 'SIGINT' ? 130 : 143
    void cleanup()
      .catch((e) => console.error('[ui-check] уборка не удалась:', e))
      .finally(() => process.exit(signalCode ?? 1))
  })
}

// ---------- тестовая папка ----------

/** Копия шаблонов maker-* (кроме maker-gui) и исходников maker-gui, которые читает набор maker (FAQ 18). */
async function prepareSources(/** @type {string} */ src) {
  const skip = new Set(['.git', 'node_modules'])
  const filter = (/** @type {string} */ from) => !skip.has(basename(from))
  for (const name of await readdir(PROJECTS)) {
    if (!name.startsWith('maker-') && name !== 'maker') continue
    if (name === 'maker-gui') continue
    await cp(join(PROJECTS, name), join(src, name), { recursive: true, filter, verbatimSymlinks: true })
  }
  const self = join(src, 'maker-gui')
  for (const part of ['backend', 'frontend/src/api', 'go.mod', 'go.sum']) {
    await cp(join(REPO, part), join(self, part), { recursive: true, filter })
  }
}

// ---------- процессы ----------

function freePort() {
  return new Promise((done, fail) => {
    const srv = createServer()
    srv.once('error', fail)
    srv.listen(0, '127.0.0.1', () => {
      const addr = srv.address()
      const port = typeof addr === 'object' && addr ? addr.port : 0
      srv.close(() => done(port))
    })
  })
}

/** Запускает make-цель в своей группе процессов (её целиком гасит уборка), вывод — в лог во временной папке. */
function startMake(/** @type {string} */ target, /** @type {Record<string, string>} */ env) {
  const logFile = join(state.tmp, `${target}.log`)
  const out = createWriteStream(logFile)
  const child = spawn('make', [target], { cwd: REPO, env: { ...process.env, ...env }, detached: true, stdio: ['ignore', 'pipe', 'pipe'] })
  child.stdout?.pipe(out)
  child.stderr?.pipe(out)
  state.procs.push({ name: target, child, logFile })
  return child
}

async function waitReady(/** @type {string} */ url, /** @type {import('node:child_process').ChildProcess} */ child, /** @type {string} */ name) {
  const deadline = Date.now() + READY_TIMEOUT
  while (Date.now() < deadline) {
    if (child.exitCode !== null || child.signalCode !== null) throw new Error(`${name} завершился до готовности`)
    try {
      const resp = await fetch(url)
      if (resp.ok) return
    } catch {
      // ещё не слушает
    }
    await new Promise((r) => setTimeout(r, 500))
  }
  throw new Error(`${name} не ответил за ${READY_TIMEOUT / 1000} с: ${url}`)
}

// ---------- тестовые данные ----------

/** @param {string} base */
function apiClient(base) {
  /** @param {string} method @param {string} path @param {unknown} [body] */
  return async (method, path, body) => {
    const resp = await fetch(base + path, {
      method,
      headers: { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
    const text = await resp.text()
    if (!resp.ok) throw new Error(`${method} ${path}: ${resp.status} ${text}`)
    return text ? JSON.parse(text) : null
  }
}

/**
 * Сервис на шаблон: контроллер с DTO-типом и endpoint с полями request/response,
 * таблица с колонками. Данные всегда одинаковые, меняется только суффикс имени сервиса.
 * @param {ReturnType<typeof apiClient>} api @param {string} name @param {string} template
 */
async function seedService(api, name, template) {
  const id = () => randomUUID()
  const sid = id()
  await api('POST', '/api/service', { id: sid, name, template })

  const cid = id()
  await api('POST', `/api/controller/service/${sid}`, { id: cid, name: 'product' })
  await api('PUT', `/api/controller/${cid}`, { name: 'product', path: '/api/product' })

  const did = id()
  await api('POST', `/api/dto/controller/${cid}`, { id: did, name: 'tag' })
  await api('POST', `/api/field/parent/${did}`, { id: id(), part: 'dto', name: 'label', type: 'string' })
  await api('POST', `/api/field/parent/${did}`, { id: id(), part: 'dto', name: 'weight', type: 'float', optional: true })

  const eid = id()
  await api('POST', `/api/endpoint/controller/${cid}`, { id: eid, name: 'search', method: 'POST', path: '/search' })
  // endpoint с пустым путём: путь необязательный (FAQ 26)
  await api('POST', `/api/endpoint/controller/${cid}`, { id: id(), name: 'archive', method: 'GET', path: '' })
  const field = (/** @type {object} */ f) => api('POST', `/api/field/parent/${eid}`, { id: id(), ...f })
  await field({ part: 'request', name: 'query', type: 'string', source: 'body' })
  await field({ part: 'request', name: 'limit', type: 'int', optional: true, source: 'query' })
  await field({ part: 'request', name: 'tags', type: 'tag', array: true, source: 'body' })
  await field({ part: 'response', name: 'items', type: 'tag', array: true })
  await field({ part: 'response', name: 'total', type: 'int' })
  await field({ part: 'response', name: 'created_at', type: 'datetime', optional: true })

  const tid = id()
  await api('POST', `/api/entity/service/${sid}`, { id: tid, name: 'product' })
  const column = (/** @type {object} */ c) => api('POST', `/api/attribute/entity/${tid}`, { id: id(), ...c })
  await column({ name_db: 'title', type: 'string', length: 255 })
  await column({ name_db: 'price', type: 'float', nullable: true })
  await column({ name_db: 'created_at', type: 'datetime' })

  // связи (FAQ 31–37): FK-колонка с целью, FK-черновик без таблицы, связка m2m
  const aid = id()
  await api('POST', `/api/entity/service/${sid}`, { id: aid, name: 'author', link_tables: [] })
  await api('POST', `/api/attribute/entity/${aid}`, { id: id(), name_db: 'name', type: 'string', length: 100 })
  await column({ name_db: 'author_id', type: 'fk', fk_table: 'author' })
  await column({ name_db: 'editor_id', type: 'fk' })

  const gid = id()
  await api('POST', `/api/entity/service/${sid}`, { id: gid, name: 'tag', link_tables: [] })
  await api('POST', `/api/attribute/entity/${gid}`, { id: id(), name_db: 'label', type: 'string', length: 50 })
  // самоссылка: обратная связь Tags в tag — условное автоимя («change me» в «Связях»)
  await api('POST', `/api/attribute/entity/${gid}`, { id: id(), name_db: 'parent_id', type: 'fk', fk_table: 'tag' })
  const lid = id()
  // связка m2m создаётся сразу с двумя таблицами (FAQ 57)
  await api('POST', `/api/entity/service/${sid}`, { id: lid, name: 'product_tag', link_tables: ['product', 'tag'] })

  // связка без пары (FAQ 9, 17): три FK, галочка m2m — оба select пусты
  const tripleId = id()
  await api('POST', `/api/entity/service/${sid}`, { id: tripleId, name: 'triple_tag', link_tables: [] })
  const triple = (/** @type {object} */ c) => api('POST', `/api/attribute/entity/${tripleId}`, { id: id(), ...c })
  await triple({ name_db: 'product_id', type: 'fk', fk_table: 'product' })
  await triple({ name_db: 'tag_id', type: 'fk', fk_table: 'tag' })
  await triple({ name_db: 'author_id', type: 'fk', fk_table: 'author' })
  await api('PUT', `/api/entity/${tripleId}`, { id: tripleId, name: 'triple_tag', m2m: true, link_columns: [] })
}

/** Свободный POSTGRES_PORT в .env тестового сервиса: порт по умолчанию на машине может быть занят. */
async function setPostgresPort(/** @type {string} */ dir) {
  const file = join(dir, '.env')
  const env = await readFile(file, 'utf8')
  const port = await freePort()
  await writeFile(file, env.replace(/^POSTGRES_PORT=.*$/m, `POSTGRES_PORT=${port}`))
}

// ---------- скриншоты ----------

/**
 * Раскрыт только тестовый сервис (ключи localStorage — JSON пути из имён, state.svelte.ts):
 * остальные свёрнуты, и подписи разделов в дереве однозначны.
 */
function expandedOnly(/** @type {any} */ s) {
  /** @type {Record<string, boolean>} */
  const expanded = {}
  const add = (/** @type {string[]} */ path) => (expanded[JSON.stringify(path)] = true)
  add([s.name])
  add([s.name, 'controllers'])
  add([s.name, 'entities'])
  for (const c of s.controllers ?? []) add([s.name, 'controllers', c.name])
  return expanded
}

const hash = (/** @type {string[]} */ path) => '#' + path.map(encodeURIComponent).join('/')

/**
 * @param {import('playwright').Page} page
 * @param {string} base
 * @param {string[]} path
 */
async function open(page, base, path) {
  await page.goto(base + '/' + hash(path))
  await page.locator('[role=treeitem][aria-selected=true]').first().waitFor()
  await page.waitForLoadState('networkidle')
}

/** Значение поля ввода — иначе ошибка прогона. @param {import('playwright').Locator} input @param {string} want */
async function expectValue(input, want) {
  const got = await input.inputValue()
  if (got !== want) throw new Error(`ожидалось значение ${want}, получено ${got}`)
}

/**
 * Перечень экранов (TASK 1–16): меню дерева и каждая страница. Скриншоты — <out>/<NN>-<имя>.png.
 * @param {import('playwright').Page} page @param {string} base @param {string} out @param {string} svc @param {string | null} self
 */
async function shoot(page, base, out, svc, self) {
  const shot = async (/** @type {string} */ file) => {
    await page.screenshot({ path: join(out, `${file}.png`) })
    log(`снят ${file}.png`)
  }
  const row = (/** @type {string} */ text) => page.getByRole('treeitem').filter({ has: page.getByText(text, { exact: true }) }).first()
  // наведение на корзину: подсветка того, что удалится; потом курсор уводится в угол
  const hover = async (/** @type {import('playwright').Locator} */ trash, /** @type {string} */ file) => {
    await trash.hover()
    await page.waitForTimeout(100)
    await shot(file)
    await page.mouse.move(0, 0)
  }
  const menu = async (/** @type {string} */ text, /** @type {string} */ file) => {
    await row(text).click({ button: 'right' })
    await page.waitForTimeout(150)
    await shot(file)
    await page.keyboard.press('Escape')
  }

  // главная «Сервисы» по пустому адресу (FAQ 3): выбранного узла нет, ждём заголовок страницы
  await page.goto(base + '/')
  await page.getByRole('heading', { name: 'Сервисы', exact: true }).waitFor()
  await page.waitForLoadState('networkidle')
  await shot('00-page-home')

  const ctl = [svc, 'controllers', 'product']
  await open(page, base, [svc])
  await shot('01-page-service')
  await hover(page.locator('.list-row').first(), '01b-hover-row-section')

  // «+ Сервис» открывает окно с именем и шаблоном (№20); пустое имя — «Создать» недоступна
  await page.locator('.toolbar button').first().click()
  const svcDlg = page.getByRole('dialog', { name: 'Добавить сервис' })
  await svcDlg.waitFor()
  if (!(await svcDlg.getByRole('button', { name: 'Создать' }).isDisabled())) throw new Error('«Создать» активна при пустом имени')
  await shot('02-dialog-service')
  await svcDlg.getByRole('button', { name: 'Отмена' }).click()

  await menu(svc, '03-menu-service')
  await menu('Контроллеры', '04-menu-controllers')
  await menu('product', '05-menu-controller')
  await menu('search', '06-menu-endpoint')
  await menu('Таблицы', '07-menu-entities')
  await row('Таблицы').locator('xpath=following-sibling::*[1]').click({ button: 'right' })
  await page.waitForTimeout(150)
  await shot('08-menu-entity')
  await page.keyboard.press('Escape')

  await open(page, base, [svc, 'controllers'])
  await shot('09-page-controllers')
  await hover(page.locator('.list-row').first().getByRole('button', { name: 'Удалить контроллер' }), '09b-hover-remove-controller')
  // окно создания контроллера (TASK 3): занятое имя — ошибка бэкенда в окне, окно открыто
  await page.getByRole('button', { name: 'Добавить контроллер' }).last().click()
  const ctlDlg = page.getByRole('dialog', { name: 'Добавить контроллер' })
  // путь следует за вводом имени сразу (follow.ts)
  await ctlDlg.locator('input').nth(0).pressSequentially('order_item')
  await expectValue(ctlDlg.locator('input').nth(1), '/api/order-item')
  await shot('09d-dialog-controller-path')
  await ctlDlg.locator('input').nth(0).fill('product')
  await expectValue(ctlDlg.locator('input').nth(1), '/api/product')
  await ctlDlg.getByRole('button', { name: 'Создать' }).click()
  await ctlDlg.getByRole('alert').waitFor()
  await shot('09c-dialog-controller-error')
  await ctlDlg.getByRole('button', { name: 'Отмена' }).click()
  await open(page, base, ctl)
  await shot('10-page-controller')
  // ввод имени на странице: путь меняется до сохранения; вернуть имя — сохранять нечего
  const ctlName = page.getByRole('textbox', { name: 'Имя' }).first()
  await ctlName.fill('')
  await ctlName.pressSequentially('product_item')
  await expectValue(page.getByRole('textbox', { name: 'Путь' }).first(), '/api/product-item')
  await shot('10e-page-controller-path-follows')
  await ctlName.fill('product')
  await ctlName.blur()
  // окно создания endpoint со страницы контроллера: имя, метод, путь
  await page.getByRole('button', { name: 'Добавить endpoint' }).last().click()
  const epDlg = page.getByRole('dialog', { name: 'Добавить endpoint' })
  await epDlg.locator('input').nth(0).fill('list')
  await shot('10d-dialog-endpoint')
  await epDlg.getByRole('button', { name: 'Отмена' }).click()
  await hover(page.locator('.dto .head').getByRole('button', { name: 'Удалить тип' }).first(), '10b-hover-remove-dto')
  await hover(page.locator('.page-header').getByRole('button', { name: 'Удалить контроллер' }), '10c-hover-remove-page')
  await open(page, base, [...ctl, 'search'])
  await shot('11-page-endpoint')
  const epName = page.getByRole('textbox', { name: 'Имя' }).first()
  await epName.fill('')
  await epName.pressSequentially('search_all')
  await expectValue(page.locator('.suffix input[type="text"]'), '/search-all')
  await shot('11e-page-endpoint-path-follows')
  await epName.fill('search')
  await epName.blur()
  await hover(page.locator('tr').nth(2).getByRole('button', { name: 'Удалить поле' }), '11b-hover-remove-field')
  await open(page, base, [...ctl, 'archive'])
  await shot('11c-page-endpoint-empty-path')
  // ошибка пути (400): красная рамка суффикса (FAQ 26, ревью №5)
  const pathInput = page.locator('.suffix input[type="text"]')
  await pathInput.fill('bad')
  await pathInput.blur()
  await page.locator('.suffix .error').waitFor()
  await shot('11d-page-endpoint-bad-path')
  await pathInput.fill('')
  await pathInput.blur()
  await open(page, base, [svc, 'entities'])
  await shot('12-page-entities')
  // окно «+ Таблица many-to-many»: имя и две таблицы (FAQ 57, №18), без создания
  await page.locator('button', { hasText: 'Таблица many-to-many' }).first().click()
  const dlg = page.getByRole('dialog', { name: 'Связь many-to-many' })
  await dlg.locator('input').fill('product_tag')
  await dlg.locator('select').nth(0).selectOption('product')
  await dlg.locator('select').nth(1).selectOption('tag')
  await shot('12b-dialog-m2m')
  await dlg.getByRole('button', { name: 'Отмена' }).click()
  await open(page, base, [svc, 'entities', 'product'])
  await shot('13-page-entity')
  await hover(page.locator('tr').nth(3).getByRole('button', { name: 'Удалить колонку' }), '13d-hover-remove-column')
  await hover(page.locator('tbody tr').nth(1).locator('td').nth(4), '13e-hover-row-column')
  // SQL миграции — всплывающим блоком под шапкой, поверх страницы
  await page.getByRole('button', { name: 'Показать SQL' }).click()
  await shot('13g-migration-sql')
  await page.getByRole('button', { name: 'Скрыть SQL' }).click()
  await open(page, base, [svc, 'entities', 'product_tag'])
  await shot('13b-page-entity-m2m')
  await open(page, base, [svc, 'entities', 'author'])
  await shot('13c-page-entity-author')
  await open(page, base, [svc, 'entities', 'tag'])
  await shot('13f-page-entity-self-ref')
  // «Перейти к таблице» (TASK 1, №15): у связки product_tag вторая FK-колонка ведёт к таблице tag
  await open(page, base, [svc, 'entities', 'product_tag'])
  await page.getByRole('button', { name: 'Перейти к таблице' }).nth(1).click()
  await page.locator('.page-header').getByText('tag', { exact: true }).waitFor()
  await shot('13h-goto-table')
  // связка без пары: оба select пусты и «не заполнено» (FAQ 9, 10, 17)
  await open(page, base, [svc, 'entities', 'triple_tag'])
  await page.getByRole('combobox', { name: 'Связующая колонка 1' }).waitFor()
  await shot('13i-page-entity-m2m-empty')
  // связка с выключенным PK: чекбокс неактивен, подсказка «Сначала включите PK» (FAQ 4)
  await open(page, base, [svc, 'entities', 'product_tag'])
  await page.getByRole('button', { name: 'Выключить PK', exact: true }).click()
  const pkCheck = page.getByRole('checkbox', { name: 'many-to-many' })
  await page.getByText('Сначала включите PK', { exact: true }).waitFor()
  if (!(await pkCheck.isDisabled())) throw new Error('чекбокс many-to-many при выключенном PK не неактивен')
  await shot('13j-page-entity-m2m-pk-off')
  if (self) {
    // у копии maker-gui два сервиса с одним именем (наборы go и maker): путь в хэше неоднозначен, выбор — щелчком по строке с меткой maker
    const fixed = page.getByRole('treeitem').filter({ has: page.getByText(self, { exact: true }) }).filter({ has: page.getByText('maker', { exact: true }) })
    await fixed.getByText(self, { exact: true }).click()
    await page.waitForLoadState('networkidle')
    await shot('14-page-service-maker')
  }

  // «Контейнеры» после docker compose up -d (FAQ 11): кнопку нажимает скилл, down -v — уборка
  await open(page, base, [svc])
  await page.getByRole('button', { name: 'docker compose up -d' }).click()
  const listed = page.locator('li', { hasText: `${svc}-db` })
  const failed = page.locator('.compose [role=alert]')
  await listed.or(failed).first().waitFor({ timeout: COMPOSE_TIMEOUT })
  await page.waitForLoadState('networkidle')
  await shot('15-containers-up')
  if (await failed.count()) throw new Error(`docker compose up -d: ${await failed.innerText()}`)

  // docker compose down через интерфейс (FAQ 7, 11): список перечитывается, ошибка — в блоке; контейнеры в очистке уберёт down -v
  await page.getByRole('button', { name: 'docker compose down' }).click()
  const empty = page.locator('.compose .hint', { hasText: 'Контейнеров нет' })
  await empty.or(failed).first().waitFor({ timeout: COMPOSE_TIMEOUT })
  await page.waitForLoadState('networkidle')
  await shot('16-containers-down')
  if (await failed.count()) throw new Error(`docker compose down: ${await failed.innerText()}`)
}

// ---------- запуск ----------

async function main() {
  const outArg = process.argv[2]
  if (!outArg) throw new Error('укажите папку для скриншотов: node scripts/ui-check.mjs <out>')
  const out = resolve(outArg)
  await mkdir(out, { recursive: true })

  state.tmp = await mkdtemp(join(tmpdir(), PREFIX))
  const src = join(state.tmp, 'src')
  log(`тестовая папка ${state.tmp}`)
  await prepareSources(src)

  const [backendPort, vitePort] = [await freePort(), await freePort()]
  checkAlive()
  const backend = `http://localhost:${backendPort}`
  const front = `http://localhost:${vitePort}`
  const dev = startMake('run-dev', { PORT: String(backendPort), MAKER_SRC_DIR: src, MAKER_GUI_DIR: join(src, 'maker-gui') })
  // --bypass-lock: vite 8 не запускает второй dev-сервер проекта, а dev-сервер пользователя может работать
  const vite = startMake('run-front', { VITE_PORT: String(vitePort), MAKER_BACKEND_URL: backend, VITE_FLAGS: '--bypass-lock' })
  await waitReady(`${backend}/api/tree`, dev, 'make run-dev')
  await waitReady(front, vite, 'make run-front')
  log(`бекенд ${backend}, vite ${front}`)

  const api = apiClient(backend)
  const tree = await api('GET', '/api/tree')
  const run = Array.from({ length: 5 }, () => 'abcdefghijklmnopqrstuvwxyz'[Math.floor(Math.random() * 26)]).join('')
  /** @type {string[]} */
  const templates = tree.templates
  if (templates.length === 0) throw new Error('нет шаблонов для создания сервиса')
  const names = templates.map((t) => `${PREFIX}${run}-${t}`)
  for (const [i, t] of templates.entries()) {
    checkAlive()
    await seedService(api, names[i], t)
    log(`создан сервис ${names[i]} (шаблон ${t})`)
  }
  for (const name of names) {
    if (existsSync(join(src, name, '.env'))) await setPostgresPort(join(src, name))
  }

  const filled = await api('GET', '/api/tree')
  const self = filled.services.find((/** @type {any} */ s) => s.fixed)?.name ?? null

  checkAlive()
  // свои обработчики сигналов: Playwright по умолчанию сам вызывает process.exit и обрывает уборку
  state.browser = await chromium.launch({ handleSIGINT: false, handleSIGTERM: false, handleSIGHUP: false })
  if (cleaning) await state.browser.close()
  for (const [i, name] of names.entries()) {
    const dir = names.length > 1 ? join(out, templates[i]) : out
    await mkdir(dir, { recursive: true })
    const context = await state.browser.newContext({ viewport: VIEWPORT })
    const expanded = expandedOnly(filled.services.find((/** @type {any} */ s) => s.name === name))
    await context.addInitScript((value) => localStorage.setItem('maker-gui:expanded', value), JSON.stringify(expanded))
    await shoot(await context.newPage(), front, dir, name, self)
    await context.close()
  }
  log(`скриншоты: ${out}`)
}

let code = 0
try {
  await main()
} catch (e) {
  // после сигнала main падает на закрытом браузере — это не ошибка проверки
  if (signalCode === null) {
    state.failed = true
    console.error(`[ui-check] ошибка: ${e instanceof Error ? e.message : e}`)
  }
  code = 1
} finally {
  await cleanup().catch((e) => console.error('[ui-check] уборка не удалась:', e))
}
process.exit(signalCode ?? code)
