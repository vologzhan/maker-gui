<script lang="ts">
  import { TEXT } from '../dictionary'
  import type { TreeEntity } from '../../api/response/tree'
  import type { TreeNode } from '../tree'
  import { saveOrReport, writeM2m } from '../actions'
  import Checkbox from '../ui/Checkbox.svelte'
  import Select from '../ui/Select.svelte'
  import GoToField from '../ui/GoToField.svelte'
  import { tableTarget } from './goTo'
  import { messageText } from '../ui/fieldErrors'
  import { addLinkColumn } from './create'
  import { linkTables } from './linkTables'
  import Message from '../ui/Message.svelte'
  import { m2mRowState, pickLink, pickValue, pickedTable, toggleM2m, type M2mBody } from './m2mRow'
  import { focusOrigin, returningFocus } from '../focusTrap'

  let { data, section }: { data: TreeEntity; section: TreeNode | null } = $props()

  let version = $state(0)
  let busy = $state(false)
  let toggled = $state<boolean | null>(null)
  let picked = $state<[number, string] | null>(null)
  const row = $derived.by(() => {
    void version
    return m2mRowState(data, linkTables(section))
  })
  const errors = $derived(data.errors.filter((e) => e.name.startsWith('link_')).map((e) => messageText(e.message)))

  async function run(op: () => Promise<void>) {
    busy = true
    try {
      await returningFocus(focusOrigin(), op)
    } finally {
      busy = false
      toggled = null
      picked = null
      version++
    }
  }

  const send = (body: M2mBody) => saveOrReport(() => writeM2m(data, body))

  function toggle(checked: boolean) {
    toggled = checked
    return run(() => send(toggleM2m(data, checked)))
  }

  function pick(index: 0 | 1, value: string) {
    picked = [index, value]
    return run(async () => {
      const table = pickedTable(value)
      const column = table === null ? null : await addLinkColumn(data.id, table)
      if (table !== null && !data.attributes.some((a) => a.id === column)) return
      const body = pickLink(data, index, column === null ? value : pickValue({ column }))
      if (body) await send(body)
    })
  }
</script>

<div class="m2m-row">
  <Checkbox text={TEXT.m2m} checked={toggled ?? row.checked} disabled={busy} onchange={toggle} />
  {#if row.checked}
    {#each row.selects as select, i (i)}
      <GoToField target={tableTarget(section, select.fkTable)}>
        <Select
          label={TEXT.linkColumn(i + 1)}
          invalid={select.empty}
          value={picked?.[0] === i ? picked[1] : select.value}
          groups={select.groups}
          disabled={busy}
          onchange={(value) => pick(i as 0 | 1, value)}
        />
      </GoToField>
    {/each}
  {/if}
</div>
{#if row.checked}
  {#each errors as text, i (i)}<Message {text} />{/each}
{/if}

<style>
  .m2m-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem;
    margin: 0.5rem 0;
  }
  .m2m-row > :global(.control-row) {
    min-width: 0;
  }
  .m2m-row :global(select) {
    min-width: 0;
  }
</style>
