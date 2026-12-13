<script lang="ts">
  import type { Snippet } from 'svelte'

  let { left, right }: { left: Snippet; right: Snippet } = $props()

  const KEY = 'maker-gui:split'

  function readWidth(): number | null {
    try {
      const n = Number(localStorage.getItem(KEY))
      return Number.isFinite(n) && n > 0 ? n : null
    } catch {
      return null
    }
  }

  let width = $state(readWidth())
  let leftEl: HTMLDivElement

  function startDrag(event: PointerEvent) {
    const startX = event.clientX
    const startWidth = leftEl.offsetWidth
    const move = (e: PointerEvent) => {
      width = startWidth + e.clientX - startX
    }
    const up = () => {
      window.removeEventListener('pointermove', move)
      window.removeEventListener('pointerup', up)
      width = leftEl.offsetWidth
      try {
        localStorage.setItem(KEY, String(width))
      } catch {
      }
    }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', up)
  }
</script>

<div class="split">
  <div class="pane left" bind:this={leftEl} style:width={width === null ? undefined : `${width}px`}>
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
    width: var(--split-width);
    min-width: var(--split-min-width);
    max-width: 50%;
  }
  .right {
    flex: 1;
  }
  .handle {
    flex: none;
    width: var(--split-handle-width);
    cursor: col-resize;
    background: var(--border);
  }
  .handle:hover {
    background: var(--accent);
  }
</style>
