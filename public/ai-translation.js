(() => {
  const {t} = window.asuI18n;
  const byId = id => document.getElementById(id);

  function mount({getView, getDocument, ensureEditing, request}) {
    const dialog = byId('ai-translation-dialog');
    const scope = byId('ai-translation-scope');
    const target = byId('ai-translation-target');
    const status = byId('ai-translation-status');
    const result = byId('ai-translation-result');
    const preview = byId('ai-translation-preview');
    const start = byId('ai-translation-start');
    const apply = byId('ai-translation-apply');
    const close = byId('ai-translation-close');
    let snapshot;
    let pending;
    let changes;

    function clearResult() {
      changes = undefined;
      preview.value = '';
      result.hidden = apply.hidden = true;
      status.textContent = '';
    }

    function setBusy(busy) {
      target.disabled = scope.disabled = start.disabled = busy;
      close.textContent = busy ? t('取消翻譯') : t('關閉');
    }

    function cancel() {
      pending?.abort();
      pending = undefined;
    }

    function sourceIsCurrent() {
      return getDocument() === snapshot.document && getView() === snapshot.view &&
        getView().state.doc === snapshot.state.doc;
    }

    byId('open-ai-translation').onclick = () => {
      const view = getView();
      snapshot = {view, state:view.state, document:getDocument()};
      const ranges = view.state.selection.ranges.filter(range => !range.empty);
      scope.options[0].disabled = !ranges.length;
      scope.value = ranges.length ? 'selection' : 'document';
      clearResult();
      setBusy(false);
      dialog.showModal();
    };
    scope.onchange = target.onchange = clearResult;
    close.onclick = () => { cancel(); dialog.close(); };
    dialog.addEventListener('cancel', cancel);
    dialog.addEventListener('close', () => {
      if (dialog.open) return;
      cancel();
      snapshot = undefined;
      clearResult();
    });

    dialog.querySelector('form').onsubmit = async event => {
      event.preventDefault();
      if (pending) return;
      clearResult();
      if (!sourceIsCurrent()) {
        status.textContent = t('原文已變更，請重新開啟翻譯。');
        return;
      }
      const {state} = snapshot;
      const ranges = scope.value === 'selection' ? state.selection.ranges.filter(range => !range.empty) :
        [{from:0, to:state.doc.length}];
      const inputs = ranges.map(({from, to}) => ({from, to, text:state.doc.sliceString(from, to)}));
      if (!inputs.some(input => input.text.trim())) {
        status.textContent = t('冇文字可以翻譯。');
        return;
      }
      const operation = new AbortController();
      const language = target.value;
      pending = operation;
      setBusy(true);
      status.textContent = t('翻譯中…');
      try {
        const translated = [];
        for (const {from, to, text} of inputs) {
          const response = text.trim() ? await request({text, target:language}, operation.signal) : {text};
          if (typeof response.text !== 'string') throw Error(t('翻譯服務回傳嘅格式有誤。'));
          translated.push({from, to, insert:response.text});
        }
        if (pending !== operation || !dialog.open) return;
        if (!sourceIsCurrent()) throw Error(t('原文已變更，請重新開啟翻譯。'));
        changes = translated.filter((edit, index) => edit.insert !== inputs[index].text);
        preview.value = translated.map(edit => edit.insert).join('\n\n');
        result.hidden = false;
        apply.hidden = !changes.length;
        status.textContent = changes.length ? '' : t('譯文同原文相同。');
      } catch (error) {
        if (pending === operation && dialog.open) status.textContent = error.message;
      } finally {
        if (pending === operation) {
          pending = undefined;
          setBusy(false);
        }
      }
    };

    apply.onclick = () => {
      if (!changes?.length || !sourceIsCurrent()) {
        clearResult();
        status.textContent = t('原文已變更，請重新開啟翻譯。');
        return;
      }
      const edit = changes;
      dialog.close();
      const view = ensureEditing();
      view.dispatch({changes:edit, userEvent:'input.transform', scrollIntoView:true});
    };
  }

  window.asuTranslation = {mount};
})();
