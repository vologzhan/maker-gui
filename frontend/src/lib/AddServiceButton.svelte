<script lang="ts">
  import AddButton from './AddButton.svelte'
  import { openServiceDialog } from './actions'

  /** «+ Сервис»: окно с именем и шаблоном (№20). */
</script>

<AddButton kind="service" onclick={openServiceDialog} />
