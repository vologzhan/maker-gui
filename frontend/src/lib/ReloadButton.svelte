<script lang="ts">
  import { saveForm, reportSaveError } from './actions'
  import { service } from '../api/controller/service'

  /** «↻ Перечитать с диска»: общая для панели над деревом и главной (FAQ 2). */
  function reload() {
    saveForm(() => service.reload({})).catch(reportSaveError)
  }
</script>

<button onclick={reload}>↻ Перечитать с диска</button>
