// @ts-check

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
const PREFIX = 'uicheck-'
const READY_TIMEOUT = 180_000
const COMPOSE_TIMEOUT = 300_000
const VIEWPORT = { width: 1680, height: 1000 }

const log = (/** @type {string} */ msg) => console.log(`[ui-check] ${msg}`)

/** @type {{ tmp: string; procs: { name: string; child: import('node:child_process').ChildProcess; logFile: string }[]; browser: import('playwright').Browser | null; failed: boolean }} */
const state = { tmp: '', procs: [], browser: null, failed: false }
/** @type {Promise<void> | null} */
let cleaning = null
/** @type {number | null} */
let signalCode = null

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

function killGroup(/** @type {import('node:child_process').ChildProcess} */ child, /** @type {NodeJS.Signals} */ sig) {
  if (child.pid === undefined) return
  try {
    process.kill(-child.pid, sig)
  } catch {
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

async function prepareSources(/** @type {string} */ src) {
  const skip = new Set(['.git', 'node_modules'])
  const filter = (/** @type {string} */ from) => !skip.has(basename(from))
  for (const name of await readdir(PROJECTS)) {
    if (!name.startsWith('maker-') && name !== 'maker') continue
    if (name === 'maker-gui') continue
    await cp(join(PROJECTS, name), join(src, name), { recursive: true, filter, verbatimSymlinks: true })
  }
  const self = join(src, 'maker-gui')
  for (const part of ['backend', 'frontend/src/api']) {
    await cp(join(REPO, part), join(self, part), { recursive: true, filter })
  }
}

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
    }
    await new Promise((r) => setTimeout(r, 500))
  }
  throw new Error(`${name} не ответил за ${READY_TIMEOUT / 1000} с: ${url}`)
}

function apiClient(base) {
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

/** @param {any} api @param {string} sid @param {'requests' | 'responses'} key @param {string} name */
async function fileIdOf(api, sid, key, name) {
  const tree = await api('GET', '/api/tree')
  return tree.services.find((/** @type {any} */ s) => s.id === sid)[key].find((/** @type {any} */ f) => f.name === name).id
}

/** @param {any} api @param {string} parent @param {object} f */
function addField(api, parent, f) {
  return api('POST', `/api/field/dto/${parent}`, {
    id: randomUUID(), name: '', type: 'string', array: false, optional: false, header: '', draft: false,
    from_path: false, from_header: false, from_body: false, from_query: false, ...f,
  })
}

/** @param {any} api @param {string} name */
async function treeService(api, name) {
  const tree = await api('GET', '/api/tree')
  return tree.services.find((/** @type {any} */ s) => s.name === name)
}

/** @param {any} api @param {string} path @param {object} body */
async function mustOk(api, method, path, body) {
  const out = await api(method, path, body)
  if (out?.errors?.length) throw new Error(`${method} ${path}: ${JSON.stringify(out.errors)}`)
  return out
}

/** Сервис-источник user: endpoint get с path, query и вложенным ответом, archive без Dto; таблица user. */
async function seedUsers(api, name, template) {
  const sid = randomUUID()
  await api('POST', '/api/service', { id: sid, name, template })
  const cid = randomUUID()
  await api('POST', `/api/controller/service/${sid}`, { id: cid, name: 'user', path: '', draft: false })
  await api('PUT', `/api/controller/${cid}`, { id: cid, name: 'user', path: '/api/user', version: '', choices: [] })
  const reqFile = await fileIdOf(api, sid, 'requests', 'user')
  const resFile = await fileIdOf(api, sid, 'responses', 'user')

  const getId = randomUUID()
  await api('POST', `/api/dto/file/${reqFile}`, { id: getId, name: 'user_get', draft: false })
  await addField(api, getId, { name: 'id', type: 'int', from_path: true })
  await addField(api, getId, { name: 'verbose', type: 'bool', optional: true, from_query: true })
  const profileId = randomUUID()
  await api('POST', `/api/dto/file/${resFile}`, { id: profileId, name: 'profile', draft: false })
  await addField(api, profileId, { name: 'born_at', type: 'datetime', optional: true })
  const userId = randomUUID()
  await api('POST', `/api/dto/file/${resFile}`, { id: userId, name: 'user', draft: false })
  await addField(api, userId, { name: 'id', type: 'int' })
  await addField(api, userId, { name: 'name', type: 'string' })
  await addField(api, userId, { name: 'email', optional: true })
  await addField(api, userId, { name: 'profile', type: 'object', dto_id: profileId, optional: true })

  const eid = randomUUID()
  await api('POST', `/api/endpoint/controller/${cid}`, { id: eid, name: 'get', method: 'GET', path: '/:id', draft: false })
  await api('PUT', `/api/endpoint/${eid}`, { id: eid, name: 'get', method: 'GET', path: '/:id', request_id: getId, response_id: userId, version: '', choices: [] })
  await api('POST', `/api/endpoint/controller/${cid}`, { id: randomUUID(), name: 'archive', method: 'GET', path: '/archive', draft: false })
  await api('POST', `/api/endpoint/controller/${cid}`, { id: randomUUID(), name: 'ping', method: 'GET', path: '/ping', draft: false })

  const tid = randomUUID()
  await api('POST', `/api/entity/service/${sid}`, { id: tid, name: 'user' })
  await api('POST', `/api/attribute/entity/${tid}`, { id: randomUUID(), name_db: 'name', type: 'string', length: 100 })
  await api('POST', `/api/attribute/entity/${tid}`, { id: randomUUID(), name_db: 'email', type: 'string', length: 255, nullable: true })
}

/** Сервис-источник billing: endpoint charge с Request и Response; у Response поле paid (его потом уберут на диске). */
async function seedBilling(api, name, template) {
  const sid = randomUUID()
  await api('POST', '/api/service', { id: sid, name, template })
  const cid = randomUUID()
  await api('POST', `/api/controller/service/${sid}`, { id: cid, name: 'billing', path: '', draft: false })
  await api('PUT', `/api/controller/${cid}`, { id: cid, name: 'billing', path: '/api/billing', version: '', choices: [] })
  const reqFile = await fileIdOf(api, sid, 'requests', 'billing')
  const resFile = await fileIdOf(api, sid, 'responses', 'billing')

  const chargeId = randomUUID()
  await api('POST', `/api/dto/file/${reqFile}`, { id: chargeId, name: 'charge', draft: false })
  await addField(api, chargeId, { name: 'amount', type: 'float', from_body: true })
  const receiptId = randomUUID()
  await api('POST', `/api/dto/file/${resFile}`, { id: receiptId, name: 'receipt', draft: false })
  await addField(api, receiptId, { name: 'id', type: 'int' })
  await addField(api, receiptId, { name: 'paid', type: 'bool' })

  const eid = randomUUID()
  await api('POST', `/api/endpoint/controller/${cid}`, { id: eid, name: 'charge', method: 'POST', path: '/charge', draft: false })
  await api('PUT', `/api/endpoint/${eid}`, { id: eid, name: 'charge', method: 'POST', path: '/charge', request_id: chargeId, response_id: receiptId, version: '', choices: [] })
}

/** Клиенты, ручной клиент и EK основного сервиса; нужны оба источника уже записаны. */
async function seedLinks(api, name) {
  const main = await treeService(api, name)
  const users = await treeService(api, `${name}-users`)
  const billing = await treeService(api, `${name}-billing`)
  const endpointOf = (/** @type {any} */ svc, /** @type {string} */ ctl, /** @type {string} */ ep) =>
    svc.controllers.find((/** @type {any} */ c) => c.name === ctl).endpoints.find((/** @type {any} */ e) => e.name === ep).id
  const select = (/** @type {string} */ clientId, /** @type {{ id: string; selected: boolean }[]} */ items) =>
    mustOk(api, 'PUT', `/api/client/${clientId}/selection`, { items })

  const usersClient = randomUUID()
  await mustOk(api, 'POST', `/api/client/service/${main.id}`, { id: usersClient, name: `${name}-users`, source_id: users.id, url: '', draft: false })
  await select(usersClient, [{ id: endpointOf(users, 'user', 'get'), selected: true }])
  const emailId = users.responses.find((/** @type {any} */ f) => f.name === 'user').dtos
    .find((/** @type {any} */ d) => d.name === 'user').fields.find((/** @type {any} */ f) => f.name === 'email').id
  await select(usersClient, [{ id: emailId, selected: false }])
  await select(usersClient, [{ id: endpointOf(users, 'user', 'ping'), selected: true }])

  const billingClient = randomUUID()
  await mustOk(api, 'POST', `/api/client/service/${main.id}`, { id: billingClient, name: `${name}-billing`, source_id: billing.id, url: '', draft: false })
  await select(billingClient, [{ id: endpointOf(billing, 'billing', 'charge'), selected: true }])

  const manual = randomUUID()
  await mustOk(api, 'POST', `/api/client/service/${main.id}`, { id: manual, name: 'payments', url: 'https://payments.example', draft: false })
  await mustOk(api, 'POST', `/api/endpoint/controller/${manual}`, { id: randomUUID(), name: 'refund', method: 'POST', path: '/refund', draft: false })

  const product = main.entities.find((/** @type {any} */ e) => e.name === 'product')
  await mustOk(api, 'POST', `/api/attribute/entity/${product.id}`, { id: randomUUID(), name_db: 'owner_id', type: 'ek', ek_service: `${name}-users`, ek_table: 'user' })
}

/** Перечитывание забывает текущую миграцию (FAQ, TestMigrationForgottenOnReload): колонка пишет её заново. */
async function addMigrationColumn(api, name) {
  const product = (await treeService(api, name)).entities.find((/** @type {any} */ e) => e.name === 'product')
  await mustOk(api, 'POST', `/api/attribute/entity/${product.id}`, { id: randomUUID(), name_db: 'sku', type: 'string', length: 64 })
}

/** Ответ ping ссылается на черновик Dto; когда Dto записан, ссылка ждёт выбора в окне (кадры 19e–19g). */
async function seedPendingResponse(api, name) {
  const users = await treeService(api, `${name}-users`)
  const file = users.responses.find((/** @type {any} */ f) => f.name === 'user').id
  const ping = users.controllers.find((/** @type {any} */ c) => c.name === 'user').endpoints.find((/** @type {any} */ e) => e.name === 'ping')
  const dto = randomUUID()
  await api('POST', `/api/dto/file/${file}`, { id: dto, name: '', draft: true })
  await api('PUT', `/api/endpoint/${ping.id}`, { name: 'ping', method: ping.method, path: ping.path, request_id: ping.request_id, response_id: dto })
  await api('PUT', `/api/dto/${dto}`, { name: 'card', file_id: file })
}

/** Устаревший клиент: поле paid убрано из Go-файла источника мимо maker-gui, затем перечитывание. */
async function makeStale(api, src, billingName) {
  const dir = join(src, billingName, 'api', 'response')
  for (const file of await readdir(dir)) {
    const path = join(dir, file)
    const text = await readFile(path, 'utf8')
    if (!/^\s*Paid\s+bool/m.test(text)) continue
    await writeFile(path, text.replace(/^\s*Paid\s+bool.*\n/m, ''))
  }
  await api('POST', '/api/service/reload', null)
}

async function seedService(api, name, template) {
  const id = () => randomUUID()
  const sid = id()
  await api('POST', '/api/service', { id: sid, name, template })

  const cid = id()
  await api('POST', `/api/controller/service/${sid}`, { id: cid, name: 'product', path: '', draft: false })
  await api('PUT', `/api/controller/${cid}`, { id: cid, name: 'product', path: '/api/product', version: '', choices: [] })

  const dtoFileOf = async (/** @type {'requests' | 'responses'} */ key, /** @type {string} */ section) => {
    const tree = await api('GET', '/api/tree')
    const found = tree.services.find((/** @type {any} */ s) => s.id === sid)[key].find((/** @type {any} */ f) => f.name === 'product')
    if (found) return found.id
    const fid = id()
    await api('POST', `/api/dto-file/service/${sid}`, { id: fid, section, name: 'product', draft: false })
    return fid
  }
  const reqFile = await dtoFileOf('requests', 'request')
  const resFile = await dtoFileOf('responses', 'response')

  const field = (/** @type {string} */ parent, /** @type {object} */ f) =>
    api('POST', `/api/field/dto/${parent}`, {
      id: id(), name: '', type: 'string', array: false, optional: false, header: '', draft: false,
      from_path: false, from_header: false, from_body: false, from_query: false, ...f,
    })

  const tagId = id()
  await api('POST', `/api/dto/file/${resFile}`, { id: tagId, name: 'tag', draft: false })
  await field(tagId, { name: 'label' })
  await field(tagId, { name: 'weight', type: 'float', optional: true })

  const resultId = id()
  await api('POST', `/api/dto/file/${resFile}`, { id: resultId, name: 'search_result', draft: false })
  await field(resultId, { name: 'items', type: 'object', array: true, dto_id: tagId })
  await field(resultId, { name: 'total', type: 'int' })
  await field(resultId, { name: 'created_at', type: 'datetime', optional: true })

  const queryId = id()
  await api('POST', `/api/dto/file/${reqFile}`, { id: queryId, name: 'search_query', draft: false })
  await field(queryId, { name: 'query', from_body: true })
  await field(queryId, { name: 'limit', type: 'int', optional: true, from_query: true })
  await field(queryId, { name: 'user_id', from_header: true })

  const eid = id()
  await api('POST', `/api/endpoint/controller/${cid}`, { id: eid, name: 'search', method: 'POST', path: '/search', draft: false })
  await api('PUT', `/api/endpoint/${eid}`, { id: eid, name: 'search', method: 'POST', path: '/search', request_id: queryId, response_id: resultId, version: '', choices: [] })
  await api('POST', `/api/endpoint/controller/${cid}`, { id: id(), name: 'archive', method: 'GET', path: '', draft: false })

  const tid = id()
  await api('POST', `/api/entity/service/${sid}`, { id: tid, name: 'product' })
  const column = (/** @type {object} */ c) => api('POST', `/api/attribute/entity/${tid}`, { id: id(), ...c })
  await column({ name_db: 'title', type: 'string', length: 255 })
  await column({ name_db: 'price', type: 'float', nullable: true })
  await column({ name_db: 'created_at', type: 'datetime' })

  const aid = id()
  await api('POST', `/api/entity/service/${sid}`, { id: aid, name: 'author', link_tables: [] })
  await api('POST', `/api/attribute/entity/${aid}`, { id: id(), name_db: 'name', type: 'string', length: 100 })
  await column({ name_db: 'author_id', type: 'fk', fk_table: 'author' })
  await column({ name_db: 'editor_id', type: 'fk' })

  const gid = id()
  await api('POST', `/api/entity/service/${sid}`, { id: gid, name: 'tag', link_tables: [] })
  await api('POST', `/api/attribute/entity/${gid}`, { id: id(), name_db: 'label', type: 'string', length: 50 })
  await api('POST', `/api/attribute/entity/${gid}`, { id: id(), name_db: 'parent_id', type: 'fk', fk_table: 'tag' })
  const lid = id()
  await api('POST', `/api/entity/service/${sid}`, { id: lid, name: 'product_tag', link_tables: ['product', 'tag'] })

  const tripleId = id()
  await api('POST', `/api/entity/service/${sid}`, { id: tripleId, name: 'triple_tag', link_tables: [] })
  const triple = (/** @type {object} */ c) => api('POST', `/api/attribute/entity/${tripleId}`, { id: id(), ...c })
  await triple({ name_db: 'product_id', type: 'fk', fk_table: 'product' })
  await triple({ name_db: 'tag_id', type: 'fk', fk_table: 'tag' })
  await triple({ name_db: 'author_id', type: 'fk', fk_table: 'author' })
  await api('PUT', `/api/entity/${tripleId}`, { id: tripleId, name: 'triple_tag', m2m: true, link_columns: [], link_tables: [] })
}

async function setPostgresPort(/** @type {string} */ dir) {
  const file = join(dir, '.env')
  const env = await readFile(file, 'utf8')
  const port = await freePort()
  await writeFile(file, env.replace(/^POSTGRES_PORT=.*$/m, `POSTGRES_PORT=${port}`))
}

function expandedOnly(/** @type {any} */ s) {
  /** @type {Record<string, boolean>} */
  const expanded = {}
  const add = (/** @type {string[]} */ path) => (expanded[JSON.stringify(path)] = true)
  add([s.name])
  add([s.name, 'api'])
  add([s.name, 'api', 'controllers'])
  add([s.name, 'entities'])
  for (const c of s.controllers ?? []) add([s.name, 'api', 'controllers', c.name])
  return expanded
}

const hash = (/** @type {string[]} */ path) => '#' + path.map(encodeURIComponent).join('/')

async function open(page, base, path) {
  await page.goto(base + '/' + hash(path))
  await page.locator('[role=treeitem][aria-selected=true]').first().waitFor()
  await page.waitForLoadState('networkidle')
}

async function expectValue(input, want) {
  const got = await input.inputValue()
  if (got !== want) throw new Error(`ожидалось значение ${want}, получено ${got}`)
}

async function expectNoFocusBesideInput(page, input) {
  const box = await input.boundingBox()
  if (!box) throw new Error('поле не видно')
  await page.mouse.click(box.x + box.width + 40, box.y + box.height / 2)
  const focused = await input.evaluate((el) => el === document.activeElement)
  if (focused) throw new Error('щелчок справа от поля поставил в него фокус')
}

const DONE = Symbol('done')

async function frameNames() {
  const text = await readFile(fileURLToPath(import.meta.url), 'utf8')
  return [...new Set([...text.matchAll(/'(\d\d[a-z]?-[a-z0-9-]+)'/g)].map((m) => m[1]))]
}

async function selectFrames(/** @type {string[]} */ args) {
  if (args.length === 0) return null
  const known = await frameNames()
  const picked = new Set()
  for (const arg of args) {
    const hits = known.filter((n) => n === arg || n.startsWith(`${arg}-`))
    if (hits.length === 0) throw new Error(`неизвестный кадр «${arg}»; есть: ${known.join(', ')}`)
    hits.forEach((n) => picked.add(n))
  }
  return picked
}

async function shoot(page, base, out, svc, self, /** @type {Set<string> | null} */ want) {
  const left = want && new Set(want)
  const shot = async (/** @type {string} */ file) => {
    if (left && !left.has(file)) return
    await page.screenshot({ path: join(out, `${file}.png`) })
    log(`снят ${file}.png`)
    left?.delete(file)
    if (left && left.size === 0) throw DONE
  }
  const row = (/** @type {string} */ text) => page.getByRole('treeitem').filter({ has: page.getByText(text, { exact: true }) }).first()
  const clickRowEnd = async (/** @type {import('playwright').Locator} */ row) => {
    const box = await row.boundingBox()
    if (!box) throw new Error('строка блока не видна')
    await row.click({ position: { x: box.width - 120, y: 10 } })
  }
  const expandRows = async () => {
    const closed = page.locator('.collapse-row .chevron[aria-expanded=false]')
    while ((await closed.count()) > 0) await closed.first().click()
  }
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

  await page.goto(base + '/')
  await page.getByRole('heading', { name: 'Services', exact: true }).waitFor()
  await page.waitForLoadState('networkidle')
  await shot('00-page-home')
  await page.getByRole('button', { name: 'Add service', exact: true }).click()
  await page.getByRole('textbox', { name: 'Name' }).first().waitFor()
  await shot('00b-home-draft-row')

  const ctl = [svc, 'api', 'controllers', 'product']
  await open(page, base, [svc])
  await shot('01-page-service')
  await hover(page.locator('.list-row').first(), '01b-hover-row-section')

  await menu('Services', '02a-menu-services')
  await row('Services').click({ button: 'right' })
  await page.getByRole('menuitem', { name: 'Add service' }).click()
  const svcDlg = page.getByRole('dialog', { name: 'Add service' })
  await svcDlg.waitFor()
  if (await svcDlg.getByRole('button', { name: 'Create' }).isDisabled()) throw new Error('«Создать» недоступна при пустом имени')
  await shot('02-dialog-service')
  await svcDlg.getByRole('textbox', { name: 'Name' }).fill(svc)
  await svcDlg.getByRole('button', { name: 'Create' }).click()
  await svcDlg.getByRole('alert').first().waitFor()
  await shot('02b-dialog-errors-service')
  await svcDlg.getByRole('button', { name: 'Cancel' }).click()

  await menu(svc, '03-menu-service')
  await row(svc).click({ button: 'right' })
  await page.getByRole('menuitem', { name: 'Delete', exact: true }).click()
  await page.getByRole('dialog').waitFor()
  await shot('03b-dialog-delete-service')
  await page.getByRole('dialog').getByRole('button', { name: 'Cancel' }).click()
  await menu('Controllers', '04-menu-controllers')
  await menu('product', '05-menu-controller')
  await menu('search', '06-menu-endpoint')
  await menu('Tables', '07-menu-entities')
  await row('Tables').locator('xpath=following-sibling::*[1]').click({ button: 'right' })
  await page.waitForTimeout(150)
  await shot('08-menu-entity')
  await page.keyboard.press('Escape')

  await open(page, base, [svc, 'api', 'controllers'])
  await shot('09a-page-controllers-collapsed')
  await expandRows()
  await shot('09-page-controllers')
  await hover(page.locator('.collapse-head').first().getByRole('button', { name: 'Delete controller' }), '09b-hover-remove-controller')
  await hover(page.locator('tbody tr').first().getByRole('button', { name: 'Delete endpoint' }), '09c-hover-remove-endpoint')
  const ctlPath = page.locator('.collapse-head').first().getByRole('textbox', { name: 'Path' })
  await ctlPath.fill('')
  await ctlPath.blur()
  await page.waitForTimeout(200)
  await shot('09f-controller-path-empty')
  await ctlPath.fill('/api/product')
  await ctlPath.blur()
  await page.waitForTimeout(200)
  await row('Controllers').click({ button: 'right' })
  await page.getByRole('menuitem', { name: 'Add controller' }).click()
  const ctlDlg = page.getByRole('dialog', { name: 'Add controller' })
  await ctlDlg.locator('input').nth(0).pressSequentially('order_item')
  await expectValue(ctlDlg.locator('input').nth(1), '/api/order-item')
  await shot('09d-dialog-controller-path')
  await ctlDlg.locator('input').nth(0).fill('product')
  await expectValue(ctlDlg.locator('input').nth(1), '/api/product')
  await ctlDlg.getByRole('button', { name: 'Create' }).click()
  await ctlDlg.getByRole('alert').waitFor()
  await shot('09c-dialog-controller-error')
  await ctlDlg.getByRole('button', { name: 'Cancel' }).click()
  await open(page, base, ctl)
  await shot('10-page-controller')
  const ctlName = page.getByRole('textbox', { name: 'Name' }).first()
  await ctlName.fill('')
  await ctlName.pressSequentially('product_item')
  await expectValue(page.getByRole('textbox', { name: 'Path' }).first(), '/api/product-item')
  await shot('10e-page-controller-path-follows')
  await ctlName.fill('product')
  await ctlName.blur()
  await row('product').first().click({ button: 'right' })
  await page.getByRole('menuitem', { name: 'Add endpoint' }).click()
  const epDlg = page.getByRole('dialog', { name: 'Add endpoint' })
  await epDlg.locator('input').nth(0).fill('list')
  await shot('10d-dialog-endpoint')
  await epDlg.getByRole('button', { name: 'Cancel' }).click()
  await hover(page.locator('.page-header').getByRole('button', { name: 'Delete controller' }), '10c-hover-remove-page')
  await page.locator('.page-header').getByRole('button', { name: 'Delete controller' }).click()
  await page.getByRole('dialog').first().waitFor()
  await shot('10f-dialog-remove-controller')
  await page.getByRole('dialog').first().getByRole('button', { name: 'Cancel' }).click()
  await open(page, base, [...ctl, 'search'])
  await shot('11-page-endpoint')
  const epName = page.getByRole('textbox', { name: 'Name' }).first()
  await epName.fill('')
  await epName.pressSequentially('search_all')
  await expectValue(page.locator('.suffix input[type="text"]'), '/search-all')
  await shot('11e-page-endpoint-path-follows')
  await epName.fill('search')
  await epName.blur()
  await open(page, base, [...ctl, 'archive'])
  await shot('11c-page-endpoint-empty-path')
  const pathInput = page.locator('.suffix input[type="text"]')
  await pathInput.fill('bad')
  await pathInput.blur()
  await page.locator('.suffix [role="alert"]').waitFor()
  await shot('11d-page-endpoint-bad-path')
  await pathInput.fill('')
  await pathInput.blur()
  await open(page, base, [svc, 'api'])
  await shot('16a-page-api')
  await open(page, base, [svc, 'api', 'requests'])
  await shot('16b-page-request')
  await open(page, base, [svc, 'api', 'requests', 'product'])
  await shot('16c-page-file')
  await open(page, base, [svc, 'api', 'requests', 'product', 'search_query'])
  await shot('16d-page-dto')
  await open(page, base, [svc, 'entities'])
  await shot('12a-page-entities-collapsed')
  await expandRows()
  await shot('12-page-entities')
  await page.getByRole('button', { name: 'Delete table' }).first().hover()
  await shot('12c-hover-remove-entity')
  await page.mouse.move(0, 0)
  await page.getByRole('button', { name: 'Delete table' }).first().click()
  await page.getByRole('dialog').waitFor()
  await shot('12e-dialog-delete-entity')
  await page.getByRole('dialog').getByRole('button', { name: 'Cancel' }).click()
  await clickRowEnd(page.locator('.collapse-row').first())
  await page.waitForTimeout(300)
  await shot('12d-entity-collapsed')
  await clickRowEnd(page.locator('.collapse-row').first())
  await row('Tables').click({ button: 'right' })
  await page.getByRole('menuitem', { name: 'Add table' }).click()
  const dlg = page.getByRole('dialog', { name: 'Add table' })
  await dlg.getByRole('checkbox', { name: 'many-to-many' }).check()
  await dlg.locator('select').nth(0).selectOption('product')
  await dlg.locator('select').nth(1).selectOption('tag')
  if ((await dlg.getByRole('textbox', { name: 'Name' }).inputValue()) !== 'product_tag') throw new Error('имя связки по умолчанию не product_tag')
  await shot('12b-dialog-m2m')
  await dlg.getByRole('button', { name: 'Cancel' }).click()
  await open(page, base, [svc, 'entities', 'product'])
  await shot('13-page-entity')
  const nameBox = page.getByRole('textbox', { name: 'Name' }).first()
  await nameBox.fill('article')
  await nameBox.blur()
  await page.getByRole('dialog').waitFor()
  await shot('13k-dialog-rename-entity')
  await page.getByRole('dialog').getByRole('button', { name: 'Cancel' }).click()
  const pkType = page.getByRole('combobox', { name: 'Type' }).first()
  const uuid = (await pkType.locator('option').allTextContents()).find((t) => /uuid/i.test(t))
  if (!uuid) throw new Error('в типе PK нет uuid')
  await pkType.selectOption({ label: uuid })
  await page.getByRole('dialog').waitFor()
  await shot('13l-dialog-change-pk')
  await page.getByRole('dialog').getByRole('button', { name: 'Cancel' }).click()
  await expectNoFocusBesideInput(page, page.getByRole('textbox', { name: 'Name' }).first())
  await hover(page.locator('tr').nth(3).getByRole('button', { name: 'Delete column' }), '13d-hover-remove-column')
  await hover(page.locator('tbody tr').nth(1).locator('td').nth(4), '13e-hover-row-column')
  await open(page, base, [svc, 'entities', 'product_tag'])
  await shot('13b-page-entity-m2m')
  await open(page, base, [svc, 'entities', 'author'])
  await shot('13c-page-entity-author')
  await open(page, base, [svc, 'entities', 'tag'])
  await shot('13f-page-entity-self-ref')
  await open(page, base, [svc, 'entities', 'product_tag'])
  await page.getByRole('button', { name: 'Go to table' }).nth(1).click()
  await page.locator('.page-header').getByText('tag', { exact: true }).waitFor()
  await shot('13h-goto-table')
  await open(page, base, [svc, 'entities', 'triple_tag'])
  await page.getByRole('combobox', { name: 'Link column 1' }).waitFor()
  await shot('13i-page-entity-m2m-empty')
  if (self) {
    const fixed = page.getByRole('treeitem').filter({ has: page.getByText(self, { exact: true }) }).filter({ has: page.getByText('maker', { exact: true }) })
    await fixed.getByText(self, { exact: true }).click()
    await page.waitForLoadState('networkidle')
    await shot('14-page-service-maker')
    await fixed.click({ button: 'right' })
    await page.getByText('No actions', { exact: true }).waitFor()
    await shot('14b-menu-service-maker')
    await page.keyboard.press('Escape')
  }

  const usersName = `${svc}-users`
  const billingName = `${svc}-billing`
  await open(page, base, [svc, 'clients'])
  await shot('17-page-clients')
  await row('Clients').click({ button: 'right' })
  await page.waitForTimeout(150)
  await shot('17a-menu-clients')
  await page.getByRole('menuitem', { name: 'Add client' }).click()
  const cliDlg = page.getByRole('dialog', { name: 'Add client' })
  await cliDlg.waitFor()
  await shot('17b-dialog-create-client')
  await cliDlg.locator('select').first().selectOption({ label: 'Manual client' })
  await cliDlg.getByRole('textbox', { name: 'Name' }).fill('payments-api')
  await cliDlg.getByRole('textbox', { name: 'URL' }).fill('not an url')
  await cliDlg.getByRole('button', { name: 'Create' }).click()
  await cliDlg.getByRole('alert').first().waitFor()
  await shot('17c-dialog-client-url-error')
  await cliDlg.getByRole('button', { name: 'Cancel' }).click()

  await open(page, base, [svc, 'clients', usersName])
  await shot('18-page-client-service')
  const timeout = page.getByRole('textbox', { name: 'Timeout, ms' }).first()
  await timeout.fill('2500')
  await timeout.blur()
  await open(page, base, [svc, 'clients', usersName])
  await expectValue(page.getByRole('textbox', { name: 'Timeout, ms' }).first(), '2500')
  const retries = page.getByRole('textbox', { name: 'Retries' }).first()
  await retries.fill('2')
  await retries.blur()
  await open(page, base, [svc, 'clients', usersName])
  await expectValue(page.getByRole('textbox', { name: 'Retries' }).first(), '2')
  await shot('18a-client-endpoint-settings')
  await timeout.fill('-5')
  await timeout.blur()
  await page.waitForTimeout(300)
  await shot('18d-client-endpoint-bad-timeout')
  await timeout.fill('2500')
  await timeout.blur()
  await open(page, base, [svc, 'clients', usersName])
  await expectValue(page.getByRole('textbox', { name: 'Timeout, ms' }).first(), '2500')

  await open(page, base, [svc, 'clients', billingName])
  await shot('18b-page-client-stale')
  await open(page, base, [svc, 'clients', 'payments'])
  await shot('18c-page-client-manual')
  await open(page, base, [svc, 'clients', 'payments', 'refund'])
  await shot('18e-page-client-manual-method')

  await open(page, base, [usersName, 'api', 'controllers', 'user', 'get'])
  await shot('19-page-endpoint-used-by')
  await open(page, base, [usersName, 'entities', 'user'])
  await shot('19a-page-table-used-by')
  await open(page, base, [svc, 'entities', 'product'])
  await shot('19b-page-table-ek')
  await open(page, base, [usersName, 'entities', 'user'])
  const tableName = page.getByRole('textbox', { name: 'Name' }).first()
  await tableName.fill('account')
  await tableName.blur()
  await page.getByRole('dialog').waitFor()
  await shot('19c-dialog-linked-services')
  await page.getByRole('dialog').getByRole('button', { name: 'Cancel' }).click()
  await open(page, base, [usersName, 'api', 'controllers', 'user', 'get'])
  await page.getByRole('combobox', { name: 'Method' }).first().selectOption('POST')
  await page.getByRole('dialog').waitFor()
  await shot('19d-dialog-change-endpoint')
  await page.getByRole('dialog').getByRole('button', { name: 'Cancel' }).click()
  await open(page, base, [usersName, 'api', 'controllers', 'user', 'get'])
  await expectValue(page.getByRole('combobox', { name: 'Method' }).first(), 'GET')

  await open(page, base, [usersName, 'api', 'controllers', 'user', 'ping'])
  const review = page.getByRole('button', { name: 'Review changes' })
  await review.waitFor()
  await shot('19e-page-endpoint-review')
  await review.click()
  await page.getByRole('dialog').waitFor()
  await shot('19f-dialog-review-endpoint')
  await page.getByRole('dialog').getByRole('button', { name: 'Change' }).click()
  await page.getByRole('dialog').waitFor({ state: 'detached' })
  await review.waitFor({ state: 'detached' })
  await shot('19g-endpoint-review-done')
  const client = await readFile(join(state.tmp, 'src', svc, 'client', usersName, 'client.go'), 'utf8')
  if (!client.includes('(*CardResponse, error)')) throw new Error('файл клиента после подтверждения не изменился')

  await open(page, base, [svc])
  const migrationBlock = page.locator('.service-section', { has: page.getByRole('heading', { name: 'Migration' }) })
  await migrationBlock.getByText('UP', { exact: true }).waitFor()
  await migrationBlock.scrollIntoViewIfNeeded()
  await shot('13g-migration-block')
  await page.getByRole('button', { name: 'docker compose up -d' }).click()
  await page.getByRole('img', { name: 'Docker is starting' }).first().waitFor({ timeout: COMPOSE_TIMEOUT })
  await shot('15a-containers-starting')
  const listed = page.locator('li', { hasText: `${svc}-db` })
  const failed = page.locator('.service-section', { has: page.getByRole('heading', { name: 'Docker' }) }).locator('[role=alert]')
  await listed.or(failed).first().waitFor({ timeout: COMPOSE_TIMEOUT })
  await page.waitForLoadState('networkidle')
  await shot('15-containers-up')
  if (await failed.count()) throw new Error(`docker compose up -d: ${await failed.innerText()}`)

  await page.getByRole('button', { name: 'docker compose down' }).click()
  const empty = page.locator('.service-section .hint', { hasText: 'No containers' })
  await empty.or(failed).first().waitFor({ timeout: COMPOSE_TIMEOUT })
  await page.waitForLoadState('networkidle')
  await shot('16-containers-down')
  if (await failed.count()) throw new Error(`docker compose down: ${await failed.innerText()}`)

  await migrationBlock.getByRole('button', { name: 'Apply migrations' }).click()
  const applied = migrationBlock.locator('.hint', { hasText: 'No new migration' })
  await applied.or(migrationBlock.locator('[role=alert]')).first().waitFor({ timeout: COMPOSE_TIMEOUT })
  await page.waitForLoadState('networkidle')
  await shot('17-migration-applied')
}

async function main() {
  const outArg = process.argv[2]
  if (!outArg) throw new Error('укажите папку для скриншотов: node scripts/ui-check.mjs <out> [кадр...]')
  const out = resolve(outArg)
  const want = await selectFrames(process.argv.slice(3))
  if (want) log(`кадры: ${[...want].join(', ')}`)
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
    await seedUsers(api, `${names[i]}-users`, t)
    await seedBilling(api, `${names[i]}-billing`, t)
    await seedService(api, names[i], t)
    await seedLinks(api, names[i])
    log(`создан сервис ${names[i]} (шаблон ${t}) с источниками и клиентами`)
  }
  for (const name of names.flatMap((n) => [n, `${n}-users`, `${n}-billing`])) {
    if (existsSync(join(src, name, '.env'))) await setPostgresPort(join(src, name))
  }
  await makeStale(api, src, `${names[0]}-billing`)
  for (const name of names) await addMigrationColumn(api, name)
  for (const name of names) await seedPendingResponse(api, name)

  const filled = await api('GET', '/api/tree')
  const self = filled.services.find((/** @type {any} */ s) => s.fixed)?.name ?? null

  checkAlive()
  state.browser = await chromium.launch({ handleSIGINT: false, handleSIGTERM: false, handleSIGHUP: false })
  if (cleaning) await state.browser.close()
  for (const [i, name] of names.entries()) {
    const dir = names.length > 1 ? join(out, templates[i]) : out
    await mkdir(dir, { recursive: true })
    const context = await state.browser.newContext({ viewport: VIEWPORT })
    const expanded = expandedOnly(filled.services.find((/** @type {any} */ s) => s.name === name))
    await context.addInitScript((value) => localStorage.setItem('maker-gui:expanded', value), JSON.stringify(expanded))
    try {
      await shoot(await context.newPage(), front, dir, name, self, want)
    } catch (error) {
      if (error !== DONE) throw error
    }
    await context.close()
  }
  log(`скриншоты: ${out}`)
}

let code = 0
try {
  await main()
} catch (e) {
  if (signalCode === null) {
    state.failed = true
    console.error(`[ui-check] ошибка: ${e instanceof Error ? e.message : e}`)
  }
  code = 1
} finally {
  await cleanup().catch((e) => console.error('[ui-check] уборка не удалась:', e))
}
process.exit(signalCode ?? code)
