<script lang="ts">
  import type { IconDef } from './icons'

  let { icon, size = 16 }: { icon: IconDef; size?: number } = $props()
</script>

<svg viewBox={icon.viewBox} width={size} height={size} aria-hidden="true">
  <path d={icon.d} fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
</svg>
