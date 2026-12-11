<script lang="ts">
  import { saveForm, reportSaveError } from './actions'
  import { service } from '../api/controller/service'

  function reload() {
    saveForm(() => service.reload({})).catch(reportSaveError)
  }
</script>

<button onclick={reload}>↻ Перечитать с диска</button>
