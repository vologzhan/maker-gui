<script lang="ts">
  import type { Snippet } from 'svelte'
  import RemoveButton from '../RemoveButton.svelte'
  import type { ItemKind } from '../labels'
  import type { TreeNode } from '../tree'
  import RemoveConfirm from './RemoveConfirm.svelte'
  import SectionHeader from './SectionHeader.svelte'

  /** Заголовок страницы: имя, затем корзина удаления в той же строке (FAQ 4, 6, 8). */
  let {
    node,
    kind,
    heading,
    deletable = true,
    meta,
  }: {
    node: TreeNode
    /** Вид элемента: подпись корзины «Удалить <что>» (FAQ 13). */
    kind: ItemKind
    heading: string
    /** У фиксированного сервиса кнопки нет (FAQ 8). */
    deletable?: boolean
    /** Текст рядом с именем, до корзины (шаблон сервиса). */
    meta?: Snippet
  } = $props()

  let confirming = $state(false)
</script>

<SectionHeader {heading} {meta}>
  {#snippet actions()}
    {#if deletable}
      <RemoveButton {kind} onclick={() => (confirming = true)} />
    {/if}
  {/snippet}
</SectionHeader>

{#if confirming}
  <RemoveConfirm {node} oncancel={() => (confirming = false)} />
{/if}
