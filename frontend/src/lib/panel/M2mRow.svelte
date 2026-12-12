<script lang="ts">
  import { TEXT } from '../dictionary'
  import type { TreeEntity } from '../../api/response/tree'
  import type { TreeNode } from '../tree'
  import { saveOrReport, writeM2m } from '../actions'
  import Checkbox from '../ui/Checkbox.svelte'
  import Select from '../ui/Select.svelte'
  import GoToField from '../ui/GoToField.svelte'
  import { tableTarget } from './goTo'
  import { m2mRowState, pickLinkColumn, toggleM2m, type M2mBody } from './m2mRow'
  import { focusOrigin, returningFocus } from '../focusTrap'

  let { data, section }: { data: TreeEntity; section: TreeNode | null } = $props()

  let version = $state(0)
  let pending = $state<M2mBody | null>(null)
  const row = $derived.by(() => {
    void version
    return m2mRowState(data)
  })

  async function write(body: M2mBody | null) {
    if (body) {
      pending = body
      await returningFocus(focusOrigin(), () => saveOrReport(() => writeM2m(data, body)))
      pending = null
    }
    version++
  }
</script>

<div class="m2m-row">
  <Checkbox text={TEXT.m2m} title={row.hint} checked={pending?.m2m ?? row.checked} disabled={row.disabled || pending !== null} onchange={(checked) => write(toggleM2m(data, checked))} />
  {#if row.hint}<span class="hint">{row.hint}</span>{/if}
  {#if row.checked}
    {#each row.selects as select, i (i)}
      <GoToField target={tableTarget(section, select.fkTable)}>
        <Select
          label={TEXT.linkColumn(i + 1)}
          invalid={select.empty}
          value={pending?.link_columns[i] ?? select.value ?? ''}
          options={select.options.map((option) => option.id)}
          optionLabel={(id) => select.options.find((option) => option.id === id)?.name_db ?? id}
          disabled={pending !== null}
          onchange={(column) => write(pickLinkColumn(data, i as 0 | 1, column))}
        />
      </GoToField>
    {/each}
  {/if}
</div>

<style>
  .m2m-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin: 8px 0;
  }
  .hint {
    color: var(--muted);
    font-size: var(--font-small);
  }
</style>
