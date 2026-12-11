<script lang="ts">
  import IconButton from '../IconButton.svelte'
  import { icons } from '../icons'
  import { treeStore } from '../state.svelte'
  import type { TreeNode } from '../tree'
  import { tableTarget } from './tableLink'

  /**
   * «Перейти к таблице» (TASK 1, №3, №15): таблица раздела по имени. Неактивна — видна, причина в подсказке.
   */
  let { section, table }: { section: TreeNode | null; table: string } = $props()

  const target = $derived(tableTarget(section, table))

  function go() {
    if (!('node' in target)) return
    treeStore.expandWithAncestors(target.node)
    treeStore.select(target.node)
  }
</script>

<IconButton
  icon={icons.tableLink}
  label={'node' in target ? 'Перейти к таблице' : target.reason}
  variant="neutral"
  disabled={!('node' in target)}
  onclick={go}
/>
