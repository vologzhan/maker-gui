<script lang="ts">
  const items = [
    { sample: '▶ ◀', cls: 'mk-tpl', text: 'шаблон' },
    { sample: '⏩ ⏪', cls: 'mk-child-mark', text: 'дочерний шаблон' },
    { sample: '⬇', cls: 'mk-key', text: 'ключевое значение' },
    { sample: 'Ns', cls: 'mk-ns', text: 'namespace' },
    { sample: '➡', cls: 'mk-sep', text: 'разделитель' },
    { sample: 'Name', cls: 'mk-name', text: 'имя' },
    { sample: '↔', cls: 'mk-cond', text: 'условие' },
  ]
</script>

<div class="legend">
  {#each items as item}
    <span class="item"><code class={item.cls}>{item.sample}</code> {item.text}</span>
  {/each}
</div>

<style>
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: 6px 14px;
    font-size: 12px;
    color: var(--fg-muted);
  }
  code {
    font-family: var(--mono);
  }
</style>
