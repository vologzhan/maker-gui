<script lang="ts">
  import { TEXT } from '../dictionary'
  import TextButton from '../panel/TextButton.svelte'

  let { onclick }: { onclick: () => void } = $props()
</script>

<div class="review">
  <TextButton text={TEXT.reviewChanges} {onclick} />
</div>

<style>
  .review {
    display: flex;
  }
</style>
