<script lang="ts">
  import type { IconDef, IconSize } from './icons'

  let { icon, size = 'base', strokeWidth = 1.5 }: { icon: IconDef; size?: IconSize; strokeWidth?: number } = $props()
</script>

<svg viewBox={icon.viewBox} style:width="var(--icon-{size})" style:height="var(--icon-{size})" aria-hidden="true">
  <path d={icon.d} fill="none" stroke="currentColor" stroke-width={strokeWidth} stroke-linecap="round" stroke-linejoin="round" />
</svg>
