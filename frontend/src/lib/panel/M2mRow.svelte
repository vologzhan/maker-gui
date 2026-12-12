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
  import { linkTables } from './linkTables'
  import Message from '../ui/Message.svelte'
  import { m2mRowState, pickLink, toggleM2m, type M2mBody } from './m2mRow'
  import { focusOrigin, returningFocus } from '../focusTrap'

  let { data, section }: { data: TreeEntity; section: TreeNode | null } = $props()

  let version = $state(0)
  let pending = $state<M2mBody | null>(null)
  let picked = $state<[number, string] | null>(null)
  const row = $derived.by(() => {
    void version
    return m2mRowState(data, linkTables(section))
  })
  const errors = $derived(data.errors.filter((e) => e.name.startsWith('link_')).map((e) => messageText(e.message)))

  async function write(body: M2mBody | null) {
    if (body) {
      pending = body
      await returningFocus(focusOrigin(), () => saveOrReport(() => writeM2m(data, body)))
      pending = null
    }
    picked = null
    version++
  }

  function pick(index: 0 | 1, value: string) {
    picked = [index, value]
    return write(pickLink(data, index, value))
  }
</script>

<div class="m2m-row">
  <Checkbox text={TEXT.m2m} checked={pending?.m2m ?? row.checked} disabled={pending !== null} onchange={(checked) => write(toggleM2m(data, checked))} />
  {#if row.checked}
    {#each row.selects as select, i (i)}
      <GoToField target={tableTarget(section, select.fkTable)}>
        <Select
          label={TEXT.linkColumn(i + 1)}
          invalid={select.empty}
          value={picked?.[0] === i ? picked[1] : select.value}
          groups={select.groups}
          placeholder={TEXT.choose}
          disabled={pending !== null}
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
    gap: 8px;
    margin: 8px 0;
  }
</style>
