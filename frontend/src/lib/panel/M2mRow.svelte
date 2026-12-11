<script lang="ts">
  import { TEXT } from '../dictionary'
  import type { TreeEntity } from '../../api/response/tree'
  import type { TreeNode } from '../tree'
  import { entity } from '../../api/controller/entity'
  import { saveForm } from '../actions'
  import Select from '../ui/Select.svelte'
  import GoToField from '../ui/GoToField.svelte'
  import { tableTarget } from './goTo'
  import { m2mRowState, pickLinkColumn, toggleM2m } from './m2mRow'

  let { data, section }: { data: TreeEntity; section: TreeNode | null } = $props()

  let version = $state(0)
  const row = $derived.by(() => {
    void version
    return m2mRowState(data)
  })

  function toggle(checked: boolean) {
    saveForm(() => entity.update(toggleM2m(data, checked)))
  }

  function pick(index: 0 | 1, column: string) {
    const body = pickLinkColumn(data, index, column)
    if (body) {
      saveForm(() => entity.update(body))
    } else {
      version++
    }
  }
</script>

<div class="m2m-row">
  <label class="check" title={row.hint}>
    <input
      type="checkbox"
      checked={row.checked}
      disabled={row.disabled}
      onchange={(e) => toggle(e.currentTarget.checked)}
    />
    <span>{TEXT.m2m}</span>
  </label>
  {#if row.hint}<span class="hint">{row.hint}</span>{/if}
  {#if row.checked}
    {#each row.selects as select, i (i)}
      <GoToField target={tableTarget(section, select.fkTable)}>
        <Select
          label={TEXT.linkColumn(i + 1)}
          missing={select.empty}
          value={select.value ?? ''}
          options={select.options.map((option) => option.id)}
          optionLabel={(id) => select.options.find((option) => option.id === id)?.name_db ?? id}
          onchange={(column) => pick(i as 0 | 1, column)}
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
  .check {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  .check input[type='checkbox'] {
    width: var(--checkbox-size);
    height: var(--checkbox-size);
    margin: 0;
  }
  .hint {
    color: var(--muted);
    font-size: var(--font-small);
  }
</style>
