<script lang="ts">
  import type { StatusTone } from '../panel/compose'

  let { tone, title, label, labeled = false }: { tone: StatusTone; title: string; label?: string; labeled?: boolean } = $props()
</script>

<span class="status {tone}" {title}>
  <span class="dot" role="img" aria-label={title}></span>
  {#if labeled && label}<span class="label">{label}</span>{/if}
</span>

<style>
  .status {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 0.3125rem;
  }
  .dot {
    box-sizing: border-box;
    width: 0.6875rem;
    height: 0.6875rem;
    border-radius: 50%;
    border: 2px solid currentColor;
    background: currentColor;
  }
  .label {
    font-size: var(--font-base);
    font-weight: 600;
  }
  .ok {
    color: var(--ok);
  }
  .ok .dot {
    box-shadow: 0 0 0 3px var(--ok-bg);
  }
  .starting {
    color: var(--warn);
  }
  .starting .dot {
    background: var(--warn-line);
    border-color: var(--warn-line);
    animation: pulse 1s ease-in-out infinite alternate;
  }
  .error {
    color: var(--danger);
  }
  .error .dot {
    box-shadow: 0 0 0 3px var(--danger-bg);
  }
  .off {
    color: var(--muted);
  }
  .off .dot {
    background: none;
  }
  @keyframes pulse {
    from {
      opacity: 1;
    }
    to {
      opacity: 0.3;
    }
  }
</style>
