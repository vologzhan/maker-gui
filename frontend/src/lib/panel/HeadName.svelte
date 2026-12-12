<script lang="ts">
  import type { ComponentProps } from 'svelte'
  import NameField from './NameField.svelte'

  let props: Omit<ComponentProps<typeof NameField>, 'hideLabel'> = $props()
</script>

<span class="name"><NameField hideLabel {...props} /></span>

<style>
  .name :global(input[type='text']) {
    font-weight: 600;
  }
</style>
