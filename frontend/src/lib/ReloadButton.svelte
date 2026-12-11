<script lang="ts">
  import { TEXT } from './dictionary'
  import { saveOrReport } from './actions'
  import { service } from '../api/controller/service'

  function reload() {
    void saveOrReport(() => service.reload({}))
  }
</script>

<button onclick={reload}>{TEXT.reloadFromDisk}</button>
