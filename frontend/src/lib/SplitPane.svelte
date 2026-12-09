<script lang="ts">
  import type { Snippet } from 'svelte'

  let { left, right }: { left: Snippet; right: Snippet } = $props()

  const KEY = 'maker-gui:split'
  const MIN = 160

  function readWidth(): number {
    try {
      const n = Number(localStorage.getItem(KEY))
      return Number.isFinite(n) && n >= MIN ? n : 320
    } catch {
      return 320
    }
  }

  let width = $state(readWidth())

  function startDrag(event: PointerEvent) {
    const startX = event.clientX
    const startWidth = width
    const move = (e: PointerEvent) => {
      width = Math.max(MIN, startWidth + e.clientX - startX)
    }
    const up = () => {
      window.removeEventListener('pointermove', move)
      window.removeEventListener('pointerup', up)
      try {
        localStorage.setItem(KEY, String(width))
      } catch {
        // localStorage недоступен — ширина не запоминается
      }
    }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', up)
  }
</script>

<div class="split">
  <div class="pane left" style:width="{width}px">
    {@render left()}
  </div>
  <div class="handle" role="separator" aria-orientation="vertical" onpointerdown={startDrag}></div>
  <div class="pane right">
    {@render right()}
  </div>
</div>

<style>
  .split {
    display: flex;
    height: 100vh;
  }
  .pane {
    min-width: 0;
    overflow: auto;
  }
  .left {
    flex: none;
  }
  .right {
    flex: 1;
  }
  .handle {
    flex: none;
    width: 4px;
    cursor: col-resize;
    background: var(--border, #ddd);
  }
  .handle:hover {
    background: var(--accent, #4a7bd0);
  }
</style>
