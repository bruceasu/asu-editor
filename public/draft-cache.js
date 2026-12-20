(() => {
  const {t} = window.asuI18n;
  function createDraftCache(request) {
    const status = document.getElementById('draft-cache-status');
    let version = '';
    let last = '';
    let pending;
    let writing = false;
    let currentWrite;
    let ready = false;

    function report(message) {
      status.textContent = message;
      status.hidden = !message;
    }

    async function load() {
      try {
        const snapshot = await request({action:'list'});
        version = snapshot.version;
        const drafts = snapshot.drafts ?? [];
        if (!drafts.length) last = JSON.stringify({active:'', drafts:[]});
        ready = true;
        return {...snapshot, drafts};
      } catch (error) {
        report(t('未能讀取磁碟草稿：{error}', {error:error.message}));
        return {drafts:[]};
      }
    }

    function schedule(drafts, active) {
      if (!ready) return;
      const payload = {active:drafts.some(draft => draft.cacheId === active) ? active : '', drafts};
      pending = {payload, signature:JSON.stringify(payload)};
      if (!writing) currentWrite = flush();
    }

    async function flush() {
      writing = true;
      try {
        while (pending) {
          const {payload, signature} = pending;
          pending = undefined;
          if (signature === last) continue;
          try {
            const result = await request({action:'save', version, ...payload}, new Blob([signature]).size < 50_000);
            version = result.version;
            last = signature;
            report(payload.drafts.length ? t('磁碟草稿已保存') : '');
          } catch (error) {
            if (error.status === 409) {
              ready = false;
              pending = undefined;
              report(t('另一個編輯器已更新磁碟草稿。可繼續用瀏覽器草稿，重新啟動後再同步。'));
            } else report(t('未能保存磁碟草稿：{error}', {error:error.message}));
          }
        }
      } finally { writing = false; }
    }

    return {load, schedule, drain:() => currentWrite};
  }
  window.asuDraftCache = {createDraftCache};
})();
