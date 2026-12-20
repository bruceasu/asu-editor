(() => {
  const {t} = window.asuI18n;
  const byId = id => document.getElementById(id);
  const encoder = new TextEncoder();
  const byteLength = text => encoder.encode(text).length;

  function cursorExcerpt(doc, cursor, limit) {
    const sampleStart = Math.max(0, cursor - limit), sampleEnd = Math.min(doc.length, cursor + limit);
    let from = sampleStart, to = sampleEnd;
    const sample = doc.sliceString(from, to);
    const pivot = cursor - from;
    const paragraph = /\n[ \t]*\n/g;
    for (const separator of sample.matchAll(paragraph)) {
      const end = separator.index + separator[0].length;
      if (end <= pivot) from = cursor - pivot + end;
      else if (separator.index >= pivot) {
        to = cursor - pivot + separator.index;
        break;
      }
    }
    const paragraphText = doc.sliceString(from, to);
    if (byteLength(paragraphText) <= limit && !/^[\uDC00-\uDFFF]|[\uD800-\uDBFF]$/.test(paragraphText)) {
      const clipped = (from === sampleStart && from > 0) || (to === sampleEnd && to < doc.length);
      return {from, to, text:paragraphText, clipped};
    }
    let left = [...doc.sliceString(from, cursor)], right = [...doc.sliceString(cursor, to)];
    if (/^[\uDC00-\uDFFF]$/.test(left[0] || '')) left = left.slice(1);
    if (/^[\uD800-\uDBFF]$/.test(right.at(-1) || '')) right = right.slice(0, -1);
    let start = left.length, end = 0, bytes = 0;
    while (start > 0 || end < right.length) {
      const takeLeft = start > 0 && (end === right.length || left.length - start <= end);
      const next = takeLeft ? left[start - 1] : right[end];
      bytes += byteLength(next);
      if (bytes > limit) break;
      if (takeLeft) start--; else end++;
    }
    const before = left.slice(start).join(''), after = right.slice(0, end).join('');
    return {from:cursor - before.length, to:cursor + after.length, text:before + after, clipped:true};
  }

  async function readStream(response, writeDelta) {
    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let buffer = '';
    try {
      for (;;) {
        const {done, value} = await reader.read();
        if (done) throw Error(t('AI 回覆中斷，請重試。'));
        buffer += decoder.decode(value, {stream:true});
        let end;
        while ((end = buffer.indexOf('\n')) >= 0) {
          const event = JSON.parse(buffer.slice(0, end));
          buffer = buffer.slice(end + 1);
          if (event.type === 'error') throw Error(event.message);
          if (event.type === 'delta') writeDelta(event.text);
          if (event.type === 'done') return event;
        }
      }
    } finally {
      await reader.cancel().catch(() => {});
    }
  }

  function highlightComparison(original, replacement, before, after) {
    const left = [...before], right = [...after];
    let start = 0, suffix = 0;
    while (start < left.length && left[start] === right[start]) start++;
    while (suffix < Math.min(left.length, right.length) - start && left.at(-suffix - 1) === right.at(-suffix - 1)) suffix++;
    for (const [node, text] of [[original, left], [replacement, right]]) {
      const changed = document.createElement('span');
      changed.className = 'changed';
      changed.textContent = text.slice(start, text.length - suffix).join('');
      node.replaceChildren(text.slice(0, start).join(''), changed, text.slice(text.length - suffix).join(''));
    }
  }

  function markdownView(renderMarkdown) {
    const allowed = new Set(['A','P','BR','HR','STRONG','B','EM','I','DEL','S','UL','OL','LI','BLOCKQUOTE',
      'PRE','CODE','SPAN','DIV','FIGURE','FIGCAPTION','H1','H2','H3','H4','H5','H6','TABLE','THEAD','TBODY','TR','TH','TD']);
    const blocked = new Set(['SCRIPT','STYLE','IFRAME','OBJECT','EMBED','SVG','MATH','TEMPLATE','LINK','META','BASE',
      'INPUT','FORM','IMG','VIDEO','AUDIO','SOURCE','NOSCRIPT']);
    const queued = new WeakMap(), rendered = new WeakMap();
    function sanitize(parent, nodes) {
      for (const node of nodes) {
        if (node.nodeType === Node.TEXT_NODE) { parent.append(document.createTextNode(node.data)); continue; }
        if (node.nodeType !== Node.ELEMENT_NODE || blocked.has(node.tagName)) continue;
        if (!allowed.has(node.tagName)) { sanitize(parent, node.childNodes); continue; }
        const copy = document.createElement(node.tagName.toLowerCase());
        if (node.tagName === 'A') {
          try {
            const url = new URL(node.getAttribute('href'), location.href);
            if (node.hasAttribute('href') && ['http:', 'https:', 'mailto:'].includes(url.protocol)) {
              copy.href = url.href;
              copy.target = '_blank';
              copy.rel = 'noopener noreferrer';
            }
          } catch {}
        }
        for (const attribute of node.tagName === 'OL' ? ['start'] : ['TH', 'TD'].includes(node.tagName) ? ['colspan','rowspan'] : []) {
          const value = node.getAttribute(attribute);
          if (value && /^\d{1,3}$/.test(value)) copy.setAttribute(attribute, value);
        }
        sanitize(copy, node.childNodes);
        parent.append(copy);
      }
    }
    return (node, text) => {
      if (!queued.has(node) && rendered.get(node) === text) return;
      if (queued.has(node)) { queued.get(node).text = text; return; }
      const job = {text};
      queued.set(node, job);
      requestAnimationFrame(() => {
        queued.delete(node);
        if (!node.isConnected) return;
        try {
          const template = document.createElement('template');
          template.innerHTML = renderMarkdown(job.text);
          const fragment = document.createDocumentFragment();
          sanitize(fragment, template.content.childNodes);
          node.replaceChildren(fragment);
        } catch {
          node.textContent = job.text;
        }
        rendered.set(node, job.text);
      });
    };
  }

  function mount({editorRoot, getView, getDocument, getLanguage, renderMarkdown, ensureEditing, onShow, showOutline, showDialog, readBudget, request}) {
    const toggle = byId('open-ai-writing'), panel = byId('ai-writing-panel');
    const form = byId('ai-writing-form'), action = byId('ai-writing-action'), scope = byId('ai-writing-scope');
    const instruction = byId('ai-writing-instruction'), context = byId('ai-writing-context');
    const result = byId('ai-writing-result'), draft = byId('ai-writing-draft'), status = byId('ai-writing-status');
    const send = byId('ai-writing-send'), stopButton = byId('ai-writing-stop');
    const copy = byId('ai-writing-copy'), insert = byId('ai-writing-insert'), compare = byId('ai-writing-compare');
    const review = byId('ai-writing-review'), replace = byId('ai-writing-replace');
    const adviceText = byId('ai-writing-advice'), adviceStatus = byId('ai-writing-advice-status');
    const adviceSource = byId('ai-writing-advice-source'), adviceExcerpt = byId('ai-writing-advice-excerpt');
    const adviceRefresh = byId('ai-writing-advice-refresh'), adviceStop = byId('ai-writing-advice-stop');
    const showMarkdown = markdownView(renderMarkdown);
    const sessions = new WeakMap();
    let activeDocument, session, limits, budgetRead, pending, advicePending;

    function defaultScope() {
      return getView().state.selection.main.empty ? 'cursor' : 'selection';
    }

    function snapshot(mode) {
      const view = getView(), {doc, selection} = view.state;
      const {from, to, head} = selection.main;
      const origin = {doc, view, document:getDocument(), cursor:head, from:head, to:head, text:''};
      if (mode === 'none') return origin;
      if (mode === 'cursor') {
        const limit = Math.min(2048, Math.floor((limits?.maxInputBytes || 8192) / 3));
        return {...origin, ...cursorExcerpt(doc, head, limit)};
      }
      const range = mode === 'document' ? {from:0, to:doc.length} : {from, to};
      const multiple = mode === 'selection' && selection.ranges.filter(item => !item.empty).length > 1;
      if (range.to - range.from > (limits?.maxInputBytes || 8192) || multiple) return {...origin, ...range, tooLarge:!multiple, multiple};
      return {...origin, ...range, text:doc.sliceString(range.from, range.to)};
    }

    function isCurrent(source) {
      return source.document === getDocument() && source.view === getView() && source.doc === source.view.state.doc;
    }

    function refreshContext() {
      if (panel.hidden || !session) return;
      const source = snapshot(scope.value);
      const bytes = byteLength(source.text);
      const budget = limits?.maxInputBytes || 8192;
      context.textContent = source.multiple ? t('請只選取一段連續文字。') : source.tooLarge || bytes >= budget ?
        t('原文超出輸入預算，請縮小範圍。') :
        t('{bytes} B 原文{excerpt} · {budget} B 輸入預算 · 最多 3 輪近期對話', {bytes:bytes.toLocaleString(), excerpt:source.clipped ? '（節錄）' : '', budget:budget.toLocaleString()});
      renderAdvice();
    }

    function renderAdvice() {
      if (!session) return;
      const advice = session.advice;
      const stale = advice?.source && (!isCurrent(advice.source) || advice.language !== getLanguage());
      showMarkdown(adviceText, advice?.text || '');
      adviceText.hidden = !advice?.text;
      adviceSource.hidden = !advice?.source?.text;
      adviceExcerpt.textContent = advice?.source?.text || '';
      if (advice?.source?.text) {
        byId('ai-writing-advice-source-label').textContent = t('分析的內容：{bytes} B{excerpt}', {
          bytes:byteLength(advice.source.text).toLocaleString(), excerpt:advice.source.clipped ? t('（節錄）') : '',
        });
      }
      adviceStatus.textContent = stale && !advicePending ? t('內容已變更，可更新建議。') : advice?.status || '';
      adviceRefresh.disabled = Boolean(pending || budgetRead);
      adviceStop.hidden = !advicePending && !budgetRead;
    }

    function stopAdvice(message) {
      const wasRunning = Boolean(budgetRead || advicePending);
      budgetRead?.abort();
      budgetRead = undefined;
      if (advicePending) {
        advicePending.controller.abort();
        advicePending = undefined;
      }
      if ((message || wasRunning) && session) {
        session.advice ||= {};
        session.advice.status = message || t('建議已停止。');
      }
      renderAdvice();
    }

    async function updateAdvice() {
      if (panel.hidden || !session || pending) return;
      stopAdvice();
      session.advice = {text:'', status:t('正在讀取 AI 設定…')};
      const controller = new AbortController();
      budgetRead = controller;
      renderAdvice();
      try {
        const budget = await readBudget(controller.signal);
        if (budgetRead !== controller || panel.hidden) return;
        budgetRead = undefined;
        limits = budget;
        refreshContext();

        const selection = snapshot('selection');
        const selectionLimit = Math.min(2048, Math.floor(limits.maxInputBytes / 3));
        let source = !selection.multiple && !selection.tooLarge && selection.text && byteLength(selection.text) <= selectionLimit
          ? selection : snapshot('cursor');
        if (!source.text.trim()) {
          const {doc} = source.view.state, start = Math.max(0, source.cursor - selectionLimit);
          const before = doc.sliceString(start, source.cursor), after = doc.sliceString(source.cursor, Math.min(doc.length, source.cursor + selectionLimit));
          const left = before.search(/\S(?=\s*$)/), right = after.search(/\S/);
          const nearest = left < 0 ? (right < 0 ? -1 : source.cursor + right) :
            right < 0 || before.length - left <= right ? start + left : source.cursor + right;
          if (nearest >= 0) source = {...source, ...cursorExcerpt(doc, nearest, selectionLimit)};
        }
        if (!source.text.trim()) {
          session.advice = {text:'', status:t('請先選取文字，或將游標移到有內容的段落。')};
          renderAdvice();
          return;
        }

        const language = getLanguage(), currentSession = session;
        const advice = currentSession.advice = {text:'', source, language, status:t('正在分析內容…')};
        const operation = {controller:new AbortController()};
        advicePending = operation;
        renderAdvice();
        try {
          const response = await request({action:'suggest', language, locale:window.asuI18n.language, excerpt:source.text, history:[]}, operation.controller.signal);
          const answer = await readStream(response, delta => {
            if (advicePending !== operation) return;
            advice.text += delta;
            renderAdvice();
          });
          if (advicePending !== operation) return;
          advice.text = answer.text;
          advice.status = t('建議已更新。');
        } catch (error) {
          if (advicePending === operation) advice.status = error.message;
        } finally {
          if (advicePending === operation) {
            advicePending = undefined;
            renderAdvice();
          }
        }
      } catch (error) {
        if (budgetRead === controller) {
          budgetRead = undefined;
          session.advice = {text:'', status:error.message};
          renderAdvice();
        }
      }
    }

    function render() {
      if (!session) return;
      const writing = Boolean(pending);
      const response = writing ? pending.partial : session.draft?.text || '';
      showMarkdown(draft, response);
      result.hidden = !response;
      send.disabled = scope.disabled = action.disabled = writing;
      stopButton.hidden = !writing;
      copy.disabled = insert.disabled = compare.disabled = writing || !session.draft?.text;
      status.textContent = writing ? t('生成草稿中…') : session.status || '';
      const history = byId('ai-writing-history');
      history.hidden = !session.history.length;
      const turns = session.history.map(({request, draft}) => {
        const item = document.createElement('li'), turn = document.createElement('details');
        const title = document.createElement('summary'), output = document.createElement('div');
        title.textContent = request;
        output.className = 'ai-markdown';
        showMarkdown(output, draft);
        turn.append(title, output);
        item.append(turn);
        return item;
      });
      byId('ai-writing-turns').replaceChildren(...turns);
      refreshContext();
    }

    function stop(message) {
      if (!pending) return;
      pending.controller.abort();
      pending = undefined;
      session.status = message || '';
      render();
    }

    function documentChanged(auto = true) {
      if (activeDocument === getDocument()) {
        const previous = session?.advice;
        refreshContext();
        if (auto && !panel.hidden && previous?.source &&
            (previous.source.view !== getView() || previous.language !== getLanguage())) updateAdvice();
        return;
      }
      stopAdvice();
      stop();
      activeDocument = getDocument();
      session = sessions.get(activeDocument);
      if (!session) {
        session = {scope:defaultScope(), instruction:'', action:'custom', history:[]};
        sessions.set(activeDocument, session);
      }
      scope.value = session.scope;
      instruction.value = session.instruction;
      action.value = session.action;
      render();
      if (auto && !panel.hidden) updateAdvice();
    }

    function hide(restoreFocus = true) {
      if (panel.hidden) return;
      stop();
      stopAdvice();
      panel.hidden = true;
      toggle.setAttribute('aria-pressed', 'false');
      if (restoreFocus) toggle.closest('.app-menu').querySelector('summary').focus();
    }

    toggle.onclick = async () => {
      if (!panel.hidden) { hide(); return; }
      panel.hidden = false;
      onShow();
      toggle.setAttribute('aria-pressed', 'true');
      documentChanged(false);
      if (!session.history.length && session.scope !== 'document') scope.value = session.scope = defaultScope();
      instruction.focus();
      updateAdvice();
    };

    byId('ai-writing-close').onclick = () => hide();
    adviceRefresh.onclick = updateAdvice;
    adviceStop.onclick = () => stopAdvice(t('建議已停止。'));
    byId('ai-writing-outline').onclick = showOutline;
    panel.addEventListener('keydown', event => {
      if (event.key === 'Escape') { event.stopPropagation(); pending ? stop(t('已停止生成。')) : hide(); }
    });
    stopButton.onclick = () => stop(t('已停止生成。'));
    for (const type of ['keyup', 'pointerup']) editorRoot.addEventListener(type, refreshContext);
    editorRoot.addEventListener('input', () => queueMicrotask(refreshContext));
    scope.onchange = () => { session.scope = scope.value; refreshContext(); };
    action.onchange = () => { session.action = action.value; };
    instruction.oninput = () => { session.instruction = instruction.value; };
    byId('ai-writing-reset').onclick = () => {
      stop();
      Object.assign(session, {history:[], draft:undefined, status:'', scope:defaultScope(), action:'custom', instruction:''});
      scope.value = session.scope;
      action.value = session.action;
      instruction.value = '';
      render();
      instruction.focus();
    };

    form.onsubmit = async event => {
      event.preventDefault();
      if (pending) return;
      stopAdvice();
      const source = snapshot(scope.value);
      const prompt = instruction.value.trim();
      const actionID = action.value;
      if (source.multiple || source.tooLarge || byteLength(source.text) >= (limits?.maxInputBytes || 8192)) {
        session.status = source.multiple ? t('請只選取一段連續文字。') : t('原文超出輸入預算，請縮小範圍。');
        render();
        return;
      }
      if (scope.value === 'selection' && !source.text) { session.status = t('請先選取要處理嘅文字。'); render(); return; }
      const requestLabel = [actionID !== 'custom' && action.selectedOptions[0].textContent, prompt].filter(Boolean).join(' — ');
      const previous = session.draft;
      const usePrevious = scope.value === 'none' && previous && isCurrent(previous.source);
      const target = usePrevious ? previous.source : {...source};
      if (actionID === 'continue' && scope.value === 'selection') target.cursor = source.to;
      const cursor = actionID === 'continue' && source.text ?
        byteLength(source.text.slice(0, target.cursor - source.from)) : undefined;
      const operation = {controller:new AbortController(), partial:''};
      const currentSession = session;
      pending = operation;
      render();
      try {
        const response = await request({action:actionID, instruction:prompt, excerpt:source.text, cursor, history:session.history}, operation.controller.signal);
        const answer = await readStream(response, delta => {
          if (pending !== operation) return;
          operation.partial += delta;
          showMarkdown(draft, operation.partial);
          result.hidden = false;
        });
        if (pending !== operation) return;
        const replaceAllowed = actionID !== 'continue' && (usePrevious ? previous.replaceAllowed : !target.clipped && target.from < target.to);
        currentSession.draft = {text:answer.text, source:target, replaceAllowed};
        currentSession.history = [...currentSession.history.slice(-2), {request:requestLabel, draft:answer.text}];
        currentSession.status = isCurrent(target) ? t('已生成草稿 · 使用 {count} 輪先前對話', {count:answer.historyUsed}) : t('原文已變更。可以複製草稿，或按目前原文重新生成。');
        currentSession.scope = 'none';
        scope.value = 'none';
        action.value = currentSession.action = 'custom';
        if (instruction.value.trim() === prompt) instruction.value = currentSession.instruction = '';
      } catch (error) {
        if (pending === operation) currentSession.status = error.message;
      } finally {
        if (pending === operation) {
          pending = undefined;
          render();
        }
      }
    };

    async function copyDraft() {
      const currentSession = session;
      try { await navigator.clipboard.writeText(currentSession.draft.text); currentSession.status = t('已複製草稿。'); }
      catch { currentSession.status = t('無法自動複製。可選取草稿再複製。'); }
      render();
    }

    function apply(replaceSource, output = session.draft) {
      if (!output || output !== session.draft || !isCurrent(output.source)) {
        session.status = t('原文已變更，請按目前原文重新生成。');
        render();
        return;
      }
      const {from, to, cursor} = output.source;
      const start = replaceSource ? from : cursor;
      const end = replaceSource ? to : cursor;
      const view = ensureEditing();
      view.dispatch({changes:{from:start, to:end, insert:output.text}, userEvent:'input.transform', scrollIntoView:true});
      session.status = t('草稿已套用，可以撤銷。');
      render();
    }

    copy.onclick = copyDraft;
    insert.onclick = () => apply(false);
    compare.onclick = () => {
      const output = session.draft;
      const current = isCurrent(output.source);
      replace.disabled = !current || !output.replaceAllowed;
      byId('ai-writing-review-status').textContent = !current ? t('原文已變更，請重新生成。') :
        !output.replaceAllowed ? t('呢份草稿可以插入。要取代原文，請選取原文再生成。') : '';
      highlightComparison(byId('ai-writing-original'), byId('ai-writing-replacement'), output.source.text, output.text);
      showDialog(review, () => { if (!replace.disabled) apply(true, output); });
    };

    return {hide, visible:() => !panel.hidden, documentChanged, contentChanged:refreshContext};
  }

  window.asuWriting = {mount};
})();
