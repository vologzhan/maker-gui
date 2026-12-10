<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { TreeNode } from '../tree'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import SectionHeader from './SectionHeader.svelte'

  /**
   * Заголовок страницы: имя узла, мета и действия в одну строку (TASK 2, FAQ 4, 8, 20 — без подписи вида).
   * Корзина узла выводится сама (для разделов ничего не рисует); extra — кнопки перед ней (например «+» раздела).
   */
  let {
    node,
    meta,
    extra,
  }: {
    node: TreeNode
    /** Текст рядом с именем, до действий (шаблон сервиса). */
    meta?: Snippet
    /** Дополнительные кнопки перед корзиной. */
    extra?: Snippet
  } = $props()
</script>

<div class="page-header">
  <SectionHeader heading={node.name} {meta}>
    {#snippet actions()}
      {#if extra}{@render extra()}{/if}
      <RemoveNodeButton {node} />
    {/snippet}
  </SectionHeader>
</div>
