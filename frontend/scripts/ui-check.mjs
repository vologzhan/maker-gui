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
    await seedService(api, names[i], t)
    log(`создан сервис ${names[i]} (шаблон ${t})`)
  }
  for (const name of names) {
    if (existsSync(join(src, name, '.env'))) await setPostgresPort(join(src, name))
  }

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
