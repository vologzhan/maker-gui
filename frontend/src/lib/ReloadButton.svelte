<script lang="ts">
  import { saveOrReport } from './actions'
  import { service } from '../api/controller/service'

  function reload() {
    void saveOrReport(() => service.reload({}))
  }
</script>

<button onclick={reload}>↻ Перечитать с диска</button>
