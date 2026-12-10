<script lang="ts">
  /**
   * Ссылка-переключатель «Показать X» / «Скрыть X». Ширина — по длинной подписи: обе подписи в одной
   * ячейке сетки, неактивная невидима, поэтому смена подписи не сдвигает соседние элементы.
   * danger — красная (ошибка).
   */
  let {
    open,
    showText,
    hideText,
    danger = false,
    onclick,
  }: { open: boolean; showText: string; hideText: string; danger?: boolean; onclick: () => void } = $props()
</script>

<button class="link toggle" class:danger aria-label={open ? hideText : showText} {onclick}>
  <span class:off={open}>{showText}</span>
  <span class:off={!open}>{hideText}</span>
</button>

<style>
  .toggle {
    display: inline-grid;
    padding: 0;
  }
  .toggle > span {
    grid-area: 1 / 1;
    text-align: left;
  }
  .off {
    visibility: hidden;
  }
  .danger {
    color: var(--danger);
  }
</style>
