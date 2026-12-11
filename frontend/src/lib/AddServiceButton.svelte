<script lang="ts">
  import AddButton from './AddButton.svelte'
  import { openServiceDialog } from './actions'

</script>

<AddButton kind="service" onclick={openServiceDialog} />
