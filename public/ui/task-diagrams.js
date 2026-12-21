(() => {
  const {t} = window.asuI18n;
  const $ = id => document.getElementById(id);
  const dialog = $('task-diagram-dialog'), picker = $('task-diagram-block');
  const container = $('task-diagram-frame'), status = $('task-diagram-status');
  const open = $('task-diagram-open'), apply = $('task-diagram-apply');
  const sample = 'flowchart LR\n  A[开始] --> B[完成]';
  let frame, timeout, phase, baseline, selected, draft;

  function diagrams(markdown) {
    const blocks = [];
    let fence = null, offset = 0;
    for (const line of markdown.split('\n')) {
      const match = /^( {0,3})(\x60{3,}|~{3,})(.*)$/.exec(line);
      if (match) {
        const [, indent, marks, info] = match;
        if (!fence && (marks[0] !== '\x60' || !info.includes('\x60'))) {
          fence = {indent, marks, mermaid: /^mermaid(?:\s|$)/i.test(info.trim()), from:offset, start: offset + line.length + 1};
        } else if (fence && marks[0] === fence.marks[0] && marks.length >= fence.marks.length && !info.trim()) {
          if (fence.mermaid) {
            const code = markdown.slice(fence.start, offset).replace(/\n$/, '').split('\n')
              .map(text => text.startsWith(fence.indent) ? text.slice(fence.indent.length) : text).join('\n');
            blocks.push({...fence, end: offset, to:offset + line.length, code});
          }
          fence = null;
        }
      }
      offset += line.length + 1;
    }
    return {blocks, incomplete: !!fence};
  }

  function archyneFrame(title, preview = false) {
    const url = new URL('/archyne/index.html', location.origin);
    url.searchParams.set('embed', '1');
    url.searchParams.set('origin', location.origin);
    if (preview) url.searchParams.set('asu-preview', '1');
    const embedded = document.createElement('iframe');
    embedded.title = title;
    embedded.setAttribute('sandbox', 'allow-scripts');
    embedded.referrerPolicy = 'no-referrer';
    embedded.src = url.href;
    return embedded;
  }

  function message(payload) {
    frame.contentWindow.postMessage(payload, '*');
  }

  function clearFrame() {
    clearTimeout(timeout);
    phase = null;
    apply.disabled = true;
    frame?.remove();
    frame = null;
  }

  function waitForReply(text, action) {
    clearTimeout(timeout);
    status.textContent = text;
    timeout = setTimeout(action, 15000);
  }

  open.onclick = () => {
    clearFrame();
    selected = draft.blocks[Number(picker.value)];
    frame = archyneFrame(t('Archyne Mermaid 编辑画布'));
    phase = 'starting';
    waitForReply(t('正在打开画布…'), () => {
      clearFrame();
      status.textContent = t('画布未能启动，请重新打开。');
    });
    container.append(frame);
  };

  picker.onchange = () => open.click();

  function replaceBlock(code) {
    if (!selected) {
      const fence = '\x60\x60\x60';
      return draft.markdown + (draft.markdown ? (draft.markdown.endsWith('\n') ? '\n' : '\n\n') : '')
        + fence + 'mermaid\n' + code + '\n' + fence + '\n';
    }
    const indented = code.split('\n').map(line => selected.indent + line).join('\n');
    return draft.markdown.slice(0, selected.start) + indented + '\n' + draft.markdown.slice(selected.end);
  }

  window.addEventListener('message', event => {
    if (!dialog.open || !frame || event.source !== frame.contentWindow || event.origin !== 'null') return;
    const result = event.data;
    if (result?.type === 'ready' && phase === 'starting') {
      phase = 'loading';
      message({type:'load', code:selected?.code.trim() ? selected.code : sample});
      return;
    }
    if (result?.type === 'loaded' && phase === 'loading') {
      phase = 'baseline';
      message({type:'getCode'});
      return;
    }
    if (result?.type === 'error') {
      clearTimeout(timeout);
      status.textContent = typeof result.message === 'string' ? result.message : t('画布无法读取此图块。');
      if (phase === 'saving') { phase = 'ready'; apply.disabled = false; }
      return;
    }
    if (result?.type !== 'code' || typeof result.code !== 'string') return;
    if (phase === 'baseline') {
      clearTimeout(timeout);
      baseline = result.code;
      phase = 'ready';
      apply.disabled = false;
      status.textContent = '';
      return;
    }
    if (phase !== 'saving') return;
    clearTimeout(timeout);
    try {
      if (!selected || result.code !== baseline) {
        const code = result.code.trimEnd();
        const fence = selected?.marks || '\x60\x60\x60';
        if (!code.trim() || new RegExp('^ {0,3}' + fence[0] + '{' + fence.length + ',}[ \\t]*$', 'm').test(code)) {
          throw Error(t('图码为空或包含会截断此 Mermaid 图块的围栏。'));
        }
        draft.write(replaceBlock(code));
      }
      dialog.close();
    } catch (error) {
      phase = 'ready';
      apply.disabled = false;
      status.textContent = error.message;
    }
  });

  apply.onclick = () => {
    if (phase !== 'ready' || !draft?.write) return;
    phase = 'saving';
    apply.disabled = true;
    waitForReply(t('正在读取图码…'), () => {
      phase = 'ready';
      apply.disabled = false;
      status.textContent = t('读取图码超时，请重试。');
    });
    message({type:'getCode'});
  };
  $('task-diagram-close').onclick = () => dialog.close();
  dialog.addEventListener('close', () => {
    clearFrame();
    draft = null;
  });

  const previews = new Map();
  const jobs = new WeakMap();
  const pending = [];
  const loadingPreview = t('正在載入 Archyne 預覽…');
  const canvasLayout = /^\s*%%\s*graph:(?:positions|waypoints)\s+\{/m;
  let rendering = false;
  let previewFrame, previewIdleTimer;

  class ArchynePreview {
    static TYPE = 'figure';

    render() {
      return '<div class="task-archyne-result"></div>';
    }
  }

  function showPreviewFailure(result, job) {
    const note = document.createElement('div');
    note.className = 'task-archyne-status';
    const message = document.createElement('span');
    message.setAttribute('role', 'status');
    message.textContent = t('Archyne 未能預覽呢個圖塊。可以查看源碼或用畫布開啟。');
    const openCanvas = document.createElement('button');
    openCanvas.type = 'button';
    openCanvas.className = 'btn';
    openCanvas.textContent = t('用 Archyne 開啟');
    openCanvas.onclick = () => job.openInCanvas(job.code);
    note.append(message, openCanvas);
    result.replaceChildren(note);
  }

  function exportPreview(code) {
    return new Promise(resolve => {
      clearTimeout(previewIdleTimer);
      const existing = previewFrame;
      const embedded = existing || archyneFrame(t('生成 Mermaid 图形预览'), true);
      let phase = existing ? 'loading' : 'starting';
      const timer = setTimeout(() => finish(null), 12000);
      function releaseFrame() {
        embedded.remove();
        previewFrame = undefined;
      }
      function finish(url) {
        clearTimeout(timer);
        window.removeEventListener('message', receive);
        if (url) previewIdleTimer = setTimeout(releaseFrame, 30000);
        else releaseFrame();
        resolve(url);
      }
      function loadDiagram() {
        phase = 'loading';
        embedded.contentWindow.postMessage({type:'load',code}, '*');
      }
      function receive(event) {
        if (event.origin !== 'null' || event.source !== embedded.contentWindow) return;
        const data = event.data;
        if (data?.type === 'ready' && phase === 'starting') {
          loadDiagram();
        } else if (data?.type === 'loaded' && phase === 'loading') {
          phase = 'exporting';
          embedded.contentWindow.postMessage({
            type:'export', options:{
              format:'svg',
              source:canvasLayout.test(code) ? 'canvas' : 'mermaid',
              theme:'default',
              background:'light',
            },
          }, '*');
        } else if (data?.type === 'exported' && phase === 'exporting') {
          const url = data.dataUrl;
          finish(typeof url === 'string' && url.length <= 2_000_000
            && /^data:image\/(?:svg\+xml|png)[;,]/i.test(url) ? url : null);
        } else if (data?.type === 'error') finish(null);
      }
      window.addEventListener('message', receive);
      if (existing) {
        loadDiagram();
      } else {
        previewFrame = embedded;
        embedded.className = 'task-archyne-renderer';
        embedded.setAttribute('aria-hidden', 'true');
        embedded.tabIndex = -1;
        document.body.append(embedded);
      }
    });
  }

  async function renderPreviews() {
    if (rendering) return;
    rendering = true;
    while (pending.length) {
      const {result, job} = pending.shift();
      const {code} = job;
      if (!result.isConnected || jobs.get(result) !== job) continue;
      if (!previews.has(code)) {
        const url = await exportPreview(code);
        if (url) {
          if (previews.size >= 10) previews.delete(previews.keys().next().value);
          previews.set(code, url);
        }
      }
      const url = previews.get(code);
      if (!result.isConnected || jobs.get(result) !== job) continue;
      if (!url) {
        showPreviewFailure(result, job);
        continue;
      }
      const image = new Image();
      image.className = 'task-archyne-preview';
      image.alt = t('Archyne Mermaid 預覽');
      image.onload = () => {
        if (result.isConnected && jobs.get(result) === job) result.replaceChildren(image);
      };
      image.onerror = () => {
        previews.delete(code);
        if (result.isConnected && jobs.get(result) === job) showPreviewFailure(result, job);
      };
      image.src = url;
    }
    rendering = false;
  }

  const visible = new IntersectionObserver(entries => {
    for (const entry of entries) {
      if (!entry.isIntersecting) continue;
      visible.unobserve(entry.target);
      const job = jobs.get(entry.target);
      if (job) pending.push({result:entry.target, job});
    }
    renderPreviews();
  });

  window.aiwTaskDiagram = {
    previewRenderer: new ArchynePreview(),
    observePreview(container, openInCanvas) {
      const observed = new Set();
      const scan = () => {
        for (const result of observed) {
          if (container.contains(result)) continue;
          visible.unobserve(result);
          observed.delete(result);
        }
        for (const figure of container.querySelectorAll('figure[data-type=mermaid]')) {
          const result = figure.querySelector('.task-archyne-result');
          const code = figure.querySelector('[data-mode=source] code')?.textContent.trim() ?? '';
          if (!result || jobs.get(result)?.code === code) continue;
          const job = {code, openInCanvas};
          jobs.set(result, job);
          if (!code) {
            showPreviewFailure(result, job);
            continue;
          }
          const loading = document.createElement('p');
          loading.className = 'task-archyne-status';
          loading.setAttribute('role', 'status');
          loading.textContent = loadingPreview;
          result.replaceChildren(loading);
          observed.add(result);
          visible.unobserve(result);
          visible.observe(result);
        }
      };
      const observer = new MutationObserver(scan);
      observer.observe(container, {childList:true, subtree:true});
      scan();
      return () => {
        observer.disconnect();
        for (const result of observed) visible.unobserve(result);
        observed.clear();
      };
    },
    open(markdown, write, {code, cursor, newBlock = false} = {}) {
      if (dialog.open) return;
      const {blocks, incomplete} = diagrams(markdown);
      draft = {markdown, write, blocks};
      picker.replaceChildren(...blocks.map(({code}, index) =>
        new Option((index + 1) + '. ' + (code.trim().split('\n')[0] || t('空白图块')).slice(0, 65), String(index))));
      apply.hidden = !write;
      if (write && !incomplete) picker.add(new Option(t('新建 Mermaid 图'), String(blocks.length)));
      open.disabled = !picker.options.length;
      status.textContent = incomplete ? t('草稿中有未闭合的代码围栏。补全后才能新建图块。')
        : t('选择一个 Mermaid 图块。');
      dialog.showModal();
      if (newBlock) {
        if (write && !incomplete) {
          picker.value = String(blocks.length);
          open.click();
        }
        return;
      }
      const candidates = blocks.flatMap((block, index) => !code || block.code.trim() === code ? [index] : []);
      const current = candidates.find(index => blocks[index].from <= cursor && cursor <= blocks[index].to) ?? candidates[0];
      if (current !== undefined) picker.value = String(current);
      if (current !== undefined || (!code && !open.disabled)) open.click();
    }
  };
})();
