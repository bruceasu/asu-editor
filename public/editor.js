(() => {
  const {t} = window.asuI18n;
  const byId = id => document.getElementById(id);
  const root = byId('markdown'), modes = byId('editor-modes');
  const modeButtons = [...modes.querySelectorAll('[data-mode]')];
  const editMode = modeButtons.find(button => button.dataset.mode === 'editOnly');
  const previewMode = modeButtons.find(button => button.dataset.mode === 'previewOnly');
  let setMarkdownView;
  const file = byId('document-file');
  const status = byId('editor-status'), open = byId('open-document');
  const save = byId('save-document'), fresh = byId('new-document');
  const tabs = byId('document-tabs');
  const encodingPicker = byId('document-encoding'), eolPicker = byId('document-eol'), menuBar = byId('app-menu-bar');
  const statusPosition = byId('status-position'), statusEncoding = byId('status-encoding');
  const statusEOL = byId('status-eol'), statusLanguage = byId('document-language');
  const saveAs = byId('save-as-document'), rename = byId('rename-document');
  const reload = byId('reload-document'), reloadWithEncoding = byId('reload-with-encoding');
  const openWithEncoding = byId('open-with-encoding'), elevatedSave = byId('save-elevated');
  const encodingDialog = byId('encoding-dialog'), selectedEncoding = byId('selected-encoding');
  const confirmDialog = byId('confirm-dialog');
  const renameDialog = byId('rename-dialog'), renameInput = byId('rename-input');
  const theme = byId('editor-theme');
  const interfaceLanguage = byId('interface-language');
  const applePlatform = /Mac|iPhone|iPad/.test(navigator.platform);
  const workspace = byId('editor-workspace'), outline = byId('editor-outline');
  const outlineToggle = byId('toggle-outline'), headingList = byId('outline-headings');
  const lineNumbersToggle = byId('toggle-line-numbers');
  const outlinePreference = 'asu-editor:outline';
  const lineNumbersPreference = 'asu-editor:line-numbers';
  const narrow = matchMedia('(max-width: 760px)');
  const storageKey = 'asu-editor:documents';
  const legacyDraftKey = 'asu-editor:draft';
  const defaultName = 'untitled.md';
  const defaultEncoding = 'utf-8';
  const lineEndings = {lf:'\n', crlf:'\r\n', cr:'\r'};
  const draftCache = window.asuDraftCache.createDraftCache(async (payload, keepalive) =>
    (await requestAPI('drafts', payload, true, keepalive)).json());
  const encodings = [
    ['utf-8','UTF-8'], ['utf-8-bom','UTF-8 BOM'],
    ['utf-16le','UTF-16 LE'], ['utf-16le-bom','UTF-16 LE BOM'],
    ['utf-16be','UTF-16 BE'], ['utf-16be-bom','UTF-16 BE BOM'],
    ['big5','Big5'], ['gb18030','GB18030'], ['gbk','GBK'], ['shift_jis','Shift_JIS'],
    ['euc-jp','EUC-JP'], ['iso-2022-jp','ISO-2022-JP'], ['euc-kr','EUC-KR'],
    ['windows-1252','Windows-1252'], ['windows-1251','Windows-1251'], ['iso-8859-1','ISO-8859-1']
  ];
  const encodingLabels = new Map(encodings);
  encodingPicker.replaceChildren(...encodings.map(([key, label]) => new Option(label, key)));
  selectedEncoding.replaceChildren(new Option(t('自動偵測'), 'auto'), ...encodings.map(([key, label]) => new Option(label, key)));
  const templates = {
    flowchart: 'flowchart LR\n  A[開始] --> B[完成]',
    sequence: 'sequenceDiagram\n  participant A as 請求方\n  participant B as 服務\n  A->>B: 提交請求\n  B-->>A: 返回結果',
    state: 'stateDiagram-v2\n  [*] --> Pending\n  Pending --> Complete: 確認',
    class: 'classDiagram\n  class Order {\n    +String id\n  }\n  Order "1" *-- "*" Item',
    er: 'erDiagram\n  CUSTOMER ||--o{ ORDER : places',
    architecture: 'architecture-beta\n  service api(server)[API]\n  service db(database)[Database]\n  api:R -- L:db',
    gantt: 'gantt\n  dateFormat YYYY-MM-DD\n  section 工作\n  開始 :a, 2026-01-01, 2d\n  驗收 :after a, 1d',
    mindmap: 'mindmap\n  root((項目))\n    目標\n    交付',
  };
  let editor;
  let cherry;
  let sourceEditor;
  let sourceLoading;
  let activeLanguage = 'markdown';
  let activation = 0;
  const languageLabels = {markdown:'Markdown', text:'Plain text', cpp:'C / C++', java:'Java', python:'Python', javascript:'JavaScript', typescript:'TypeScript', jsx:'JSX', tsx:'TSX', sql:'SQL', json:'JSON'};
  const fileLanguages = new Map([
    ...['md','markdown','mdown','mkd'].map(ext => [ext, 'markdown']),
    ...['c','cc','cpp','cxx','c++','h','hh','hpp','hxx'].map(ext => [ext, 'cpp']),
    ...['js','mjs','cjs'].map(ext => [ext, 'javascript']),
    ...['ts','mts','cts'].map(ext => [ext, 'typescript']),
    ['java','java'], ['py','python'], ['pyw','python'], ['pyi','python'], ['jsx','jsx'], ['tsx','tsx'], ['sql','sql'],
    ['json','json'], ['mongo','json'],
  ]);
  const sourcePanel = document.createElement('div');
  sourcePanel.className = 'source-editor-panel';
  sourcePanel.hidden = true;
  const htmlPreview = document.createElement('section');
  htmlPreview.className = 'html-page-preview';
  htmlPreview.hidden = true;
  htmlPreview.setAttribute('aria-label', t('HTML 預覽'));
  const htmlToolbar = document.createElement('div');
  htmlToolbar.className = 'html-preview-toolbar';
  const htmlSourceButton = document.createElement('button');
  htmlSourceButton.className = 'btn';
  htmlSourceButton.type = 'button';
  htmlSourceButton.textContent = t('顯示 HTML 原碼');
  const htmlReloadButton = document.createElement('button');
  htmlReloadButton.className = 'btn';
  htmlReloadButton.type = 'button';
  htmlReloadButton.textContent = t('重新載入');
  htmlToolbar.append(htmlSourceButton, htmlReloadButton);
  const htmlPreviewStatus = document.createElement('p');
  htmlPreviewStatus.setAttribute('role', 'status');
  htmlPreviewStatus.hidden = true;
  const htmlFrame = document.createElement('iframe');
  htmlFrame.title = t('HTML 預覽');
  htmlFrame.setAttribute('sandbox', 'allow-same-origin');
  htmlFrame.referrerPolicy = 'no-referrer';
  htmlFrame.hidden = true;
  htmlPreview.append(htmlToolbar, htmlPreviewStatus, htmlFrame);
  sourcePanel.append(htmlPreview);
  const htmlPreviewButton = byId('toggle-html-preview');
  const runDatabaseButton = byId('run-database-document');
  let htmlPreviewRequest;
  let runningDatabaseDocument = false;
  let saveTimer;
  const documents = [];
  const tabVisits = new Map();
  let tabVisitOrder = 0;
  let recentFiles = [];
  let recentWrites = Promise.resolve();
  let recentPositionTimer;
  let lastRecentPosition;
  const viewStates = new Map();
  const fileSources = new Map();
  let apiFeatures;
  let workspacePanel;
  let macros;
  let writer;
  let fileOperation = false;
  let pluginCommands = [];
  const pluginButtons = new Map();
  const palettePluginCommands = [];
  let browserOpenEncoding = 'auto';
  let nextDocumentId = 1;
  let activeDocument;
  let storedSession = null;
  let tabSignature;
  let outlineMarkdown;
  let outlineLanguage;
  let headings = [];
  const sourceOutlines = new Map();
  let scanningSymbols = false;
  let queuedSymbolScan = false;
  const autoSymbolLimit = 1024 * 1024;

  function updateCursorStatus(state) {
    if (!state) return;
    const {doc, selection} = state;
    const line = doc.lineAt(selection.main.head);
    statusPosition.textContent = t('第 {line} 行，第 {column} 欄', {line:line.number, column:selection.main.head - line.from + 1});
    byId('line-count').textContent = t('{count} 行', {count:doc.lines});
    const selected = selection.ranges.reduce((count, range) => count + range.to - range.from, 0);
    const counter = byId('status-selection');
    counter.hidden = selected === 0;
    if (selected) counter.textContent = t('已選 {count}', {count:selected});
  }

  function trackCursorStatus(view) {
    const dispatch = view.dispatchTransactions;
    view.dispatchTransactions = (transactions, source) => {
      const previous = view.state;
      dispatch.call(view, transactions, source);
      if (editor?.getCodeMirror() === view && (previous.doc !== view.state.doc || !previous.selection.eq(view.state.selection))) {
        updateCursorStatus(view.state);
      }
    };
  }

  function closeAppMenu(menu, restoreFocus = false) {
    if (!menu) return;
    menu.open = false;
    if (restoreFocus) menu.querySelector('summary').focus();
  }

  menuBar.addEventListener('click', event => {
    const button = event.target.closest('.app-menu-panel button');
    const menu = button?.closest('.app-menu[open]');
    if (menu) closeAppMenu(menu, true);
  }, {capture:true});
  menuBar.addEventListener('keydown', event => {
    const menu = event.target.closest('.app-menu');
    if (!menu || event.target.matches('select')) return;
    if (event.key === 'Escape' && menu.open) {
      event.preventDefault();
      closeAppMenu(menu, true);
    } else if (event.target.matches('summary') && ['ArrowLeft', 'ArrowRight'].includes(event.key)) {
      event.preventDefault();
      const menus = [...menuBar.querySelectorAll('.app-menu')];
      const step = event.key === 'ArrowRight' ? 1 : -1;
      const nextMenu = menus[(menus.indexOf(menu) + step + menus.length) % menus.length];
      if (menu.open) nextMenu.open = true;
      nextMenu.querySelector('summary').focus();
    } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      menu.open = true;
      const items = [...menu.querySelectorAll('.app-menu-panel :is(button,select):enabled:not([hidden])')];
      if (!items.length) return;
      const index = items.indexOf(event.target);
      const next = event.key === 'ArrowDown' ? index + 1 : (index < 0 ? items.length - 1 : index - 1);
      items[(next + items.length) % items.length]?.focus();
    }
  });
  menuBar.addEventListener('focusout', event => {
    if (!menuBar.contains(event.relatedTarget)) closeAppMenu(menuBar.querySelector('[open]'));
  });
  document.addEventListener('pointerdown', event => {
    if (!menuBar.contains(event.target)) closeAppMenu(menuBar.querySelector('[open]'));
  });

  function setOutlineOpen(visible) {
    if (visible) writer?.hide(false);
    if (visible && narrow.matches) workspacePanel?.hide();
    const restoreFocus = !visible && outline.contains(document.activeElement);
    outline.hidden = !visible;
    outlineToggle.setAttribute('aria-pressed', String(visible));
    if (restoreFocus) outlineToggle.closest('.app-menu').querySelector('summary').focus();
  }

  function restoreOutline() {
    if (writer?.visible()) {
      if (narrow.matches) workspacePanel?.hide();
      return;
    }
    let visible = !narrow.matches;
    try {
      const preference = localStorage.getItem(outlinePreference);
      if (preference !== null) visible = preference === 'true';
    } catch {}
    setOutlineOpen(visible);
  }

  restoreOutline();
  narrow.addEventListener('change', restoreOutline);
  outlineToggle.onclick = () => {
    setOutlineOpen(outline.hidden);
    try { localStorage.setItem(outlinePreference, String(!outline.hidden)); } catch {}
  };
  function setLineNumbers(visible) {
    root.dataset.lineNumbers = String(visible);
    lineNumbersToggle.setAttribute('aria-pressed', String(visible));
    editor?.getCodeMirror().requestMeasure();
  }
  try { setLineNumbers(localStorage.getItem(lineNumbersPreference) !== 'false'); }
  catch { setLineNumbers(true); }
  lineNumbersToggle.onclick = () => {
    const visible = root.dataset.lineNumbers === 'false';
    setLineNumbers(visible);
    try { localStorage.setItem(lineNumbersPreference, String(visible)); } catch {}
  };
  outline.addEventListener('keydown', event => {
    if (event.key !== 'Escape') return;
    setOutlineOpen(false);
    outlineToggle.closest('.app-menu').querySelector('summary').focus();
  });

  function updateOutline(markdown) {
    const cached = sourceOutlines.get(activeDocument.id);
    const outlineSource = activeLanguage === 'markdown' ? markdown : cached?.text === markdown && cached.language === symbolLanguage() ? cached.symbols : null;
    if (outlineMarkdown === outlineSource && outlineLanguage === activeLanguage) return;
    outlineMarkdown = outlineSource;
    outlineLanguage = activeLanguage;
    headings = outlineSource === null ? [] : activeLanguage === 'markdown' ? window.aiwMarkdown.collectHeadings(markdown) : outlineSource;
    const baseLevel = headings.reduce((level, heading) => Math.min(level, heading.level || 1), 6);
    headingList.replaceChildren(...headings.map(({title, level = 1, kind}, index) => {
      const item = document.createElement('li');
      item.style.setProperty('--heading-depth', String(level - baseLevel));
      const button = document.createElement('button');
      button.type = 'button';
      button.dataset.headingIndex = String(index);
      if (activeLanguage === 'markdown') {
        button.dataset.headingLevel = String(level);
        const label = document.createElement('span');
        label.className = 'outline-heading-level';
        label.textContent = `(h${level}) `;
        button.append(label);
      }
      button.append(document.createTextNode(title.replace(/\s+\{#[A-Za-z0-9-]+\}$/, '')));
      if (kind) button.title = kind;
      item.append(button);
      return item;
    }));
    byId('outline-empty').hidden = headings.length > 0;
    byId('outline-empty').textContent = activeLanguage === 'markdown' ? t('目前未有標題。') : outlineSource ? t('未搵到符號。') :
      symbolLanguage() ? t('用「檢視 → 掃描程式碼符號」建立大綱。') : t('目前文件類型未有符號大綱。');
  }

  headingList.onclick = event => {
    const button = event.target.closest('button[data-heading-index]');
    if (!button || !editor) return;
    const markdown = editor.getMarkdown();
    updateOutline(markdown);
    if (!button.isConnected) return;
    const index = Number(button.dataset.headingIndex);
    const {line} = headings[index];
    const mode = modeButtons.find(button => button.getAttribute('aria-pressed') === 'true').dataset.mode;
    if (narrow.matches) setOutlineOpen(false);
    if (activeLanguage !== 'markdown' || mode !== 'previewOnly') {
      const view = editor.getCodeMirror();
      view.dispatch({selection:{anchor:view.state.doc.line(Math.min(line, view.state.doc.lines)).from}, scrollIntoView:true});
      view.focus();
    }
    if (activeLanguage === 'markdown' && mode !== 'editOnly') {
      const previewer = editor.getPreviewer();
      const rendered = [...previewer.getDomContainer().querySelectorAll('h1[id], h2[id], h3[id], h4[id], h5[id], h6[id]')];
      if (rendered.length === headings.length && rendered.every((node, i) => Number(node.tagName[1]) === headings[i].level)) {
        rendered[index].scrollIntoView({block:'start', inline:'nearest'});
      } else {
        previewer.scrollToLineNumWithOffset(line, 8);
      }
      if (mode === 'previewOnly' && narrow.matches) outlineToggle.closest('.app-menu').querySelector('summary').focus();
    }
  };

  function symbolLanguage() {
    if (activeLanguage === 'markdown') return '';
    const file = activeDocument?.path || activeDocument?.name || '';
    if (/\.c$/i.test(file)) return 'c';
    if (/\.sh$/i.test(file)) return 'sh';
    return ['cpp', 'java', 'javascript', 'jsx', 'typescript', 'tsx', 'python', 'sql'].includes(activeLanguage) ? activeLanguage : '';
  }

  function scanSourceOutlineAutomatically() {
    const language = symbolLanguage();
    if (!editor || !activeDocument || !apiFeatures || !language) return;
    if (scanningSymbols) { queuedSymbolScan = true; return; }
    const text = editor.getMarkdown();
    if (text.length > autoSymbolLimit || !text.trim() || new TextEncoder().encode(text).length > autoSymbolLimit) return;
    const cached = sourceOutlines.get(activeDocument.id);
    if (cached?.text === text && cached.language === language) return;
    scanSourceOutline(false);
  }

  async function scanSourceOutline(manual = true, command = pluginCommands.find(item => item.workflow === 'outline')) {
    const language = symbolLanguage();
    if (!language || scanningSymbols || !command) return;
    const doc = activeDocument;
    const text = editor.getMarkdown();
    scanningSymbols = true;
    updatePluginControls();
    try {
      const data = await runPluginCommand(command, {text, name:doc.name, language});
      if (activeDocument !== doc || editor.getMarkdown() !== text || symbolLanguage() !== language) {
        if (manual) throw Error(t('文件已修改或切換，請重新掃描。'));
        return;
      }
      sourceOutlines.set(doc.id, {text, language, symbols:data.symbols.map(({name, kind, line}) => ({title:name, kind, line}))});
      if (manual) setOutlineOpen(true);
      updateOutline(text);
    } catch (error) {
      if (manual) status.textContent = t('未能掃描符號：{error}', {error:error.message});
      else if (activeDocument === doc && editor.getMarkdown() === text && symbolLanguage() === language) {
        byId('outline-empty').textContent = t('未能掃描符號：{error}', {error:error.message});
      }
    }
    finally {
      scanningSymbols = false;
      updatePluginControls();
      if (queuedSymbolScan) {
        queuedSymbolScan = false;
        scanSourceOutlineAutomatically();
      }
    }
  }

  function applyTheme() {
    document.documentElement.dataset.editorTheme = theme.value;
    editor?.setTheme(theme.value === 'light' ? 'default' : 'dark');
  }

  function detectedLanguage(doc) {
    const extension = /\.([^.\\/]+)$/.exec(doc.name)?.[1].toLowerCase();
    return fileLanguages.get(extension) || 'text';
  }

  function languageFor(doc) {
    return doc.languageMode || detectedLanguage(doc);
  }

  function editorKind(language) {
    return language === 'markdown' ? 'markdown' : 'source';
  }

  function languageLabel(language) {
    return language === 'text' ? t('純文字') : languageLabels[language];
  }

  function getSourceEditor() {
    if (!sourceLoading) {
      sourceLoading = window.aiwMarkdown.loadSourceEditor().then(() => {
        sourceEditor = window.asuSourceEditor.mount(sourcePanel, changed, {
          phrases:window.asuI18n.sourcePhrases,
          contentLabel:t('文件內容'),
        });
        trackCursorStatus(sourceEditor.view);
      }).catch(error => { sourceLoading = undefined; throw error; });
    }
    return sourceLoading;
  }

  function setLanguage(language) {
    activeLanguage = language;
    const markdown = language === 'markdown';
    cherry.wrapperDom.hidden = !markdown;
    sourcePanel.hidden = markdown;
    statusLanguage.textContent = languageLabel(language);
    for (const button of modeButtons) button.disabled = !markdown;
    for (const button of menuBar.querySelectorAll('[data-menu-mode]')) button.disabled = !markdown;
    updateHTMLPreview();
  }

  function updateHTMLPreview(refresh = false) {
    const html = activeLanguage !== 'markdown' && /\.html?$/i.test(activeDocument?.name ?? '');
    const preview = html && activeDocument.htmlPreview === true;
    htmlPreviewButton.hidden = !html;
    htmlPreviewButton.setAttribute('aria-pressed', String(preview));
    htmlPreview.hidden = !preview;
    if (sourceEditor) sourceEditor.view.dom.hidden = preview;
    if (!preview) {
      if (htmlPreviewRequest) {
        htmlPreviewRequest.controller.abort();
        htmlPreviewRequest = undefined;
        htmlFrame.removeAttribute('src');
      }
      return;
    }
    const doc = activeDocument;
    const {markdown, grant} = doc;
    if (!refresh && htmlPreviewRequest?.doc === doc &&
        htmlPreviewRequest.markdown === markdown && htmlPreviewRequest.grant === grant) return;
    htmlPreviewRequest?.controller.abort();
    const controller = new AbortController();
    htmlPreviewRequest = {doc, markdown, grant, controller};
    htmlFrame.hidden = true;
    htmlFrame.removeAttribute('src');
    htmlPreviewStatus.hidden = false;
    htmlPreviewStatus.textContent = t('載入中…');
    requestAPI('html-preview', {html:markdown, grant}, true, false, controller.signal)
      .then(response => response.json())
      .then(({url}) => {
        if (controller.signal.aborted) return;
        htmlFrame.src = url;
        htmlFrame.hidden = false;
        htmlPreviewStatus.hidden = true;
      })
      .catch(error => {
        if (!controller.signal.aborted) htmlPreviewStatus.textContent = t('未能預覽 HTML：{error}', {error:error.message});
      });
  }

  htmlReloadButton.onclick = () => updateHTMLPreview(true);

  htmlPreviewButton.onclick = htmlSourceButton.onclick = () => {
    if (htmlPreviewButton.hidden) return;
    activeDocument.htmlPreview = !activeDocument.htmlPreview;
    storeDraft();
    if (activeDocument.htmlPreview) htmlSourceButton.focus();
    else editor.getCodeMirror().focus();
  };

  function editorFacade() {
    const isMarkdown = () => activeLanguage === 'markdown';
    return {
      getCodeMirror: () => isMarkdown() ? cherry.getCodeMirror() : sourceEditor.view,
      getMarkdown: () => isMarkdown() ? cherry.getMarkdown() : sourceEditor.view.state.doc.toString(),
      setMarkdown(text, keepCursor) {
        if (isMarkdown()) cherry.setMarkdown(text, keepCursor);
        else sourceEditor.view.setState(sourceEditor.state(text, activeLanguage));
      },
      clearUndoRedo() { if (isMarkdown()) cherry.clearUndoRedo(); },
      refreshPreviewer() { if (isMarkdown()) cherry.refreshPreviewer(); },
      setTheme: theme => cherry.setTheme(theme),
      getPreviewer: () => cherry.getPreviewer(),
      toolbar: {onClick(event, action) {
        if (isMarkdown()) cherry.toolbar.onClick(event, action);
        else if (action === 'undo' || action === 'redo') sourceEditor[action]();
      }},
      toolbarRight: {onClick(event, action) {
        if (isMarkdown()) cherry.toolbarRight.onClick(event, action);
        else if (action === 'search') sourceEditor.search();
        else if (action === 'fullScreen') {
          const change = document.fullscreenElement ? document.exitFullscreen() : sourcePanel.requestFullscreen();
          change.catch(error => { status.textContent = error.message; });
        }
      }},
    };
  }
  try {
    const savedTheme = localStorage.getItem('asu-editor:theme');
    if ([...theme.options].some(option => option.value === savedTheme)) theme.value = savedTheme;
  } catch {}
  applyTheme();
  theme.onchange = () => {
    applyTheme();
    try { localStorage.setItem('asu-editor:theme', theme.value); } catch {}
  };

  function documentLine(doc) {
    const states = viewStates.get(doc.id);
    const state = doc === activeDocument ? editor?.getCodeMirror().state :
      (states?.[editorKind(languageFor(doc))] || states?.source || states?.markdown)?.state;
    return state?.doc.lineAt(state.selection.main.head).number || 0;
  }

  function rememberFile(doc, action = 'visit', line = documentLine(doc)) {
    if (!doc.grant) return;
    const body = {action, grant:doc.grant, line};
    recentWrites = recentWrites.then(() => requestAPI('recent', body, true)).catch(() => {});
  }

  async function refreshRecentFiles() {
    if (!apiFeatures) return;
    await recentWrites;
    recentFiles = await (await requestAPI('recent', {action:'list'}, true)).json();
  }

  function createDocument(name, raw = '', {encoding = defaultEncoding, grant, path, revision, savedMarkdown} = {}) {
    const markdown = raw.replace(/\r\n?/g, '\n');
    const lineEnding = detectLineEnding(raw);
    const doc = {
      id:nextDocumentId++, cacheId:crypto.randomUUID(), name, markdown, encoding, grant, path, revision, lineEnding:requiredEOL(path || name) || lineEnding,
      savedMarkdown:savedMarkdown ?? markdown, savedName:name, savedEncoding:encoding, savedLineEnding:lineEnding
    };
    documents.push(doc);
    return doc;
  }

  function createBlankDocument() {
    const names = new Set(documents.map(doc => doc.name));
    let name = defaultName;
    for (let suffix = 2; names.has(name); suffix += 1) name = `untitled-${suffix}.md`;
    return createDocument(name);
  }

  function restoreDocuments() {
    try {
      storedSession = localStorage.getItem(storageKey);
      const session = JSON.parse(storedSession);
      if (Array.isArray(session?.documents)) {
        const seen = new Set();
        for (const doc of session.documents) {
          if (!Number.isSafeInteger(doc?.id) || doc.id < 1 || seen.has(doc.id) ||
              typeof doc.name !== 'string' || typeof doc.markdown !== 'string') continue;
          seen.add(doc.id);
          documents.push({
            id:doc.id, cacheId:typeof doc.cacheId === 'string' ? doc.cacheId : crypto.randomUUID(), name:doc.name, markdown:doc.markdown,
            encoding:encodingLabels.has(doc.encoding) ? doc.encoding : defaultEncoding,
            grant:typeof doc.grant === 'string' ? doc.grant : undefined,
            path:typeof doc.path === 'string' ? doc.path : undefined,
            revision:typeof doc.revision === 'string' ? doc.revision : undefined,
            languageMode:Object.hasOwn(languageLabels, doc.languageMode) ? doc.languageMode : undefined,
            viewMode:modeButtons.some(button => button.dataset.mode === doc.viewMode) ? doc.viewMode : undefined,
            htmlPreview:doc.htmlPreview === true || undefined,
            lineEnding:requiredEOL(doc.path || doc.name) || (Object.values(lineEndings).includes(doc.lineEnding) ? doc.lineEnding : '\n'),
            savedLineEnding:Object.values(lineEndings).includes(doc.savedLineEnding) ? doc.savedLineEnding : doc.lineEnding || '\n',
            savedMarkdown:typeof doc.savedMarkdown === 'string' ? doc.savedMarkdown : doc.markdown,
            savedName:typeof doc.savedName === 'string' ? doc.savedName : doc.name,
            savedEncoding:encodingLabels.has(doc.savedEncoding) ? doc.savedEncoding :
              encodingLabels.has(doc.encoding) ? doc.encoding : defaultEncoding
          });
          nextDocumentId = Math.max(nextDocumentId, doc.id + 1);
        }
        if (documents.length) return documents.find(doc => doc.id === session.activeId) || documents[0];
      }
    } catch {}
    try {
      const draft = JSON.parse(localStorage.getItem(legacyDraftKey));
      if (typeof draft?.name === 'string' && typeof draft.markdown === 'string') {
        return createDocument(draft.name, draft.markdown, {savedMarkdown:''});
      }
    } catch {}
    return createBlankDocument();
  }

  function isDirty(doc) {
    return doc.markdown !== doc.savedMarkdown || doc.name !== doc.savedName || doc.encoding !== doc.savedEncoding || doc.lineEnding !== doc.savedLineEnding;
  }

  function restoreDiskDrafts(snapshot) {
    for (const draft of snapshot.drafts) {
      const existing = documents.find(doc => doc.cacheId === draft.cacheId || (draft.grant && doc.grant === draft.grant));
      if (existing) {
        if (!isDirty(existing)) Object.assign(existing, draft, {markdown:draft.markdown || ''});
        continue;
      }
      const doc = createDocument(draft.name, draft.markdown || '', draft);
      Object.assign(doc, draft, {markdown:draft.markdown || ''});
    }
  }

  function cachePendingDrafts() {
    const drafts = documents.filter(isDirty).map(doc => {
      const {cacheId, name, markdown, encoding, grant, path, revision, lineEnding, savedMarkdown, savedName, savedEncoding, savedLineEnding} = doc;
      return {cacheId, name, markdown, encoding, grant, path, revision, lineEnding, savedMarkdown, savedName, savedEncoding, savedLineEnding};
    });
    draftCache.schedule(drafts, activeDocument.cacheId);
  }

  function renderTabs() {
    const signature = JSON.stringify([activeDocument.id, documents.map(doc => [doc.id, doc.name, isDirty(doc)])]);
    if (signature === tabSignature) return;
    tabSignature = signature;
    const items = document.createDocumentFragment();
    for (const doc of documents) {
      const active = doc === activeDocument;
      const item = document.createElement('div');
      item.className = 'document-tab';
      item.classList.toggle('is-active', active);
      item.setAttribute('role', 'presentation');
      const tab = document.createElement('button');
      tab.type = 'button';
      tab.id = 'document-tab-' + doc.id;
      tab.className = 'document-tab-name';
      tab.dataset.tabId = String(doc.id);
      tab.setAttribute('role', 'tab');
      tab.setAttribute('aria-selected', String(active));
      tab.setAttribute('aria-controls', root.id);
      tab.tabIndex = active ? 0 : -1;
      tab.textContent = tab.title = doc.name;
      item.append(tab);
      if (isDirty(doc)) {
        const dot = document.createElement('span');
        dot.className = 'document-tab-dirty';
        dot.setAttribute('aria-hidden', 'true');
      tab.setAttribute('aria-label', t('{name}，有未儲存嘅變更', {name:doc.name}));
        item.append(dot);
      }
      const close = document.createElement('button');
      close.type = 'button';
      close.className = 'document-tab-close';
      close.dataset.closeId = String(doc.id);
      close.tabIndex = -1;
    close.setAttribute('aria-label', t('關閉 {name}', {name:doc.name}));
      close.title = t('關閉文件');
      close.textContent = '×';
      item.append(close);
      items.append(item);
    }
    tabs.replaceChildren(items);
    root.setAttribute('aria-labelledby', 'document-tab-' + activeDocument.id);
    tabs.hidden = false;
  }

  function captureDocument() {
    activeDocument.markdown = editor.getMarkdown();
  }

  function storeDraft() {
    if (!editor || !activeDocument) return;
    captureDocument();
    updateHTMLPreview();
    updateFileControls();
    renderTabs();
    updateOutline(activeDocument.markdown);
    updateCursorStatus(editor.getCodeMirror().state);
    try {
      const snapshot = JSON.stringify({
        activeId:activeDocument.id,
        documents:documents.map(({id, cacheId, name, markdown, encoding, grant, path, revision, lineEnding, languageMode, viewMode, htmlPreview, savedMarkdown, savedName, savedEncoding, savedLineEnding}) => ({
          id, cacheId, name, markdown, encoding, grant, path, revision, lineEnding, languageMode, viewMode, htmlPreview,
          savedMarkdown:markdown === savedMarkdown ? undefined : savedMarkdown,
          savedName:name === savedName ? undefined : savedName,
          savedEncoding:encoding === savedEncoding ? undefined : savedEncoding,
          savedLineEnding:lineEnding === savedLineEnding ? undefined : savedLineEnding
        }))
      });
      if (snapshot !== storedSession) {
        if (localStorage.getItem(storageKey) !== storedSession) {
          status.textContent = t('另一個瀏覽器分頁已更新草稿，請下載目前變更。');
          return;
        }
        localStorage.setItem(storageKey, snapshot);
        storedSession = snapshot;
      }
      status.textContent = isDirty(activeDocument) ? t('草稿已存喺此瀏覽器') : t('就緒');
    } catch {
      status.textContent = t('未能儲存瀏覽器草稿。');
    }
    cachePendingDrafts();
  }

  function changed() {
    writer?.contentChanged();
    clearTimeout(saveTimer);
    saveTimer = setTimeout(storeDraft, 250);
  }

  interfaceLanguage.onchange = () => {
    storeDraft();
    if (window.asuI18n.saveLanguage(interfaceLanguage.value)) location.reload();
  };

  function activateDocument(doc, startEditing = false, line = 0) {
    const language = languageFor(doc);
    const ticket = ++activation;
    if (language !== 'markdown' && !sourceEditor) {
      getSourceEditor().then(() => {
        if (ticket === activation && documents.includes(doc)) activateDocument(doc, startEditing, line);
      }).catch(error => { status.textContent = error.message; });
      return;
    }
    macros?.beforeSwitch(doc, editorKind(activeLanguage) !== editorKind(language));
    tabVisits.set(doc.id, ++tabVisitOrder);
    let view = editor.getCodeMirror();
    const focusTab = tabs.contains(document.activeElement);
    const transferFocus = view.hasFocus && activeLanguage !== language;
    if (activeDocument !== doc || activeLanguage !== language) {
      clearTimeout(saveTimer);
      const sameDocument = activeDocument === doc;
      const oldSelection = sameDocument ? view.state.selection : undefined;
      const scrollTop = sameDocument ? view.scrollDOM.scrollTop : undefined;
      if (activeDocument) {
        rememberFile(activeDocument, 'position');
        captureDocument();
        const states = viewStates.get(activeDocument.id) || {};
        states[editorKind(activeLanguage)] = {state:view.state, scrollTop:view.scrollDOM.scrollTop, language:activeLanguage, markdown:activeDocument.markdown};
        viewStates.set(activeDocument.id, states);
      }
      activeDocument = doc;
      setLanguage(language);
      view = editor.getCodeMirror();
      const previous = viewStates.get(doc.id)?.[editorKind(language)];
      if (previous?.markdown === doc.markdown) {
        if (previous.state !== view.state) view.setState(previous.state);
        if (language !== 'markdown' && previous.language !== language) sourceEditor.setLanguage(language);
      } else {
        editor.setMarkdown(doc.markdown, false);
        editor.clearUndoRedo();
        view.dispatch({selection:{anchor:0}});
      }
      if (oldSelection && !view.state.selection.eq(oldSelection)) {
        const {anchor, head} = oldSelection.main;
        const clamp = position => Math.min(position, view.state.doc.length);
        view.dispatch({selection:{anchor:clamp(anchor), head:clamp(head)}});
      }
      applyTheme();
      if (language === 'markdown') setMarkdownView(doc.viewMode || 'editOnly');
      if (!line) requestAnimationFrame(() => {
        if (activeDocument === doc && editor.getCodeMirror() === view) view.scrollDOM.scrollTop = scrollTop ?? previous?.scrollTop ?? 0;
      });
    }
    if (startEditing) {
      if (language !== 'markdown' || doc.viewMode !== 'previewOnly') view.focus();
    } else if (transferFocus && (language !== 'markdown' || previewMode.getAttribute('aria-pressed') !== 'true')) view.focus();
    if (line > 0) {
      const position = view.state.doc.line(Math.min(line, view.state.doc.lines)).from;
      view.dispatch({selection:{anchor:position}, scrollIntoView:true});
    }
    writer?.documentChanged();
    rememberFile(doc);
    storeDraft();
    scanSourceOutlineAutomatically();
    if (focusTab && !startEditing) focusActiveTab();
    byId('document-tab-' + doc.id).parentElement.scrollIntoView({block:'nearest', inline:'nearest'});
  }

  function focusActiveTab() {
    byId('document-tab-' + activeDocument.id).focus();
  }

  function switchDocument(step) {
    if (documents.length < 2) return;
    const index = documents.indexOf(activeDocument);
    activateDocument(documents[(index + step + documents.length) % documents.length]);
  }

  function askSave(doc) {
    const dialog = byId('unsaved-document');
    byId('unsaved-message').textContent = t('要先儲存「{name}」嘅變更嗎？', {name:doc.name});
    dialog.returnValue = '';
    return new Promise(resolve => {
      dialog.addEventListener('close', () => resolve(dialog.returnValue), {once:true});
      dialog.showModal();
    });
  }

  let closingDocument = false;
  async function closeDocument(doc) {
    if (!doc || closingDocument || quitting || fileOperation || document.querySelector('dialog[open]')) return;
    closingDocument = true;
    try {
      captureDocument();
      if (isDirty(doc)) {
        const choice = await askSave(doc);
        if (choice === 'save') {
          if (!await saveFile(false, false, false, doc) || isDirty(doc)) return;
        } else if (choice !== 'discard') return;
      }
      removeDocument(doc);
      if (doc.grant) await runFileOperation(() => removeClosedWorkspaceFiles([doc.grant]));
    } finally {
      closingDocument = false;
    }
  }

  let quitting = false;
  async function quitEditor() {
    if (quitting || closingDocument || fileOperation || document.querySelector('dialog[open]')) return;
    quitting = true;
    try {
      const discarded = new Set();
      while (true) {
        captureDocument();
        const doc = documents.find(item => !discarded.has(item) && isDirty(item));
        if (!doc) break;
        const choice = await askSave(doc);
        if (choice === 'save') {
          if (!await saveFile(false, false, false, doc) || isDirty(doc)) return;
        } else if (choice === 'discard') discarded.add(doc);
        else return;
      }
      document.body.inert = true;
      const closedGrants = [...discarded].map(doc => doc.grant);
      discarded.forEach(removeDocument);
      storeDraft();
      await removeClosedWorkspaceFiles(closedGrants);
      await draftCache.drain();
      await requestAPI('quit', {}, true);
      byId('editor-exited').hidden = false;
      document.body.classList.add('editor-exited');
      window.close();
    } catch (error) {
      status.textContent = error.message;
    } finally {
      document.body.inert = false;
      quitting = false;
    }
  }

  byId('close-document').onclick = () => closeDocument(activeDocument);
  byId('quit-editor').onclick = quitEditor;

  function removeDocument(doc) {
    rememberFile(doc, 'position');
    const index = documents.indexOf(doc);
    documents.splice(index, 1);
    viewStates.delete(doc.id);
    tabVisits.delete(doc.id);
    sourceOutlines.delete(doc.id);
    fileSources.delete(doc.id);
    if (doc === activeDocument) {
      activeDocument = undefined;
      activateDocument(documents[index] || documents[index - 1] || createBlankDocument());
    } else {
      storeDraft();
    }
    focusActiveTab();
  }

  function openCanvas(code, {newBlock = false} = {}) {
    if (activeLanguage !== 'markdown') return;
    const doc = activeDocument;
    const markdown = editor.getMarkdown();
    const cursor = editor.getCodeMirror().state.selection.main.head;
    window.aiwTaskDiagram.open(markdown, updated => {
      if (activeDocument !== doc || editor.getMarkdown() !== markdown) throw Error(t('草稿已變更，請重新開啟圖塊。'));
      editor.setMarkdown(updated);
      editor.refreshPreviewer();
      storeDraft();
    }, {code, cursor, newBlock});
  }

  tabs.onclick = event => {
    const button = event.target.closest('button');
    const doc = documents.find(doc => doc.id === Number(button?.dataset.closeId || button?.dataset.tabId));
    if (!doc) return;
    if (button.dataset.closeId) closeDocument(doc);
    else activateDocument(doc);
  };
  tabs.onkeydown = event => {
    if (event.target.getAttribute('role') !== 'tab') return;
    const index = documents.indexOf(activeDocument);
    let next;
    switch (event.key) {
      case 'ArrowLeft': next = documents[(index + documents.length - 1) % documents.length]; break;
      case 'ArrowRight': next = documents[(index + 1) % documents.length]; break;
      case 'Home': next = documents[0]; break;
      case 'End': next = documents.at(-1); break;
      case 'Delete':
        event.preventDefault();
        closeDocument(activeDocument);
        return;
      default: return;
    }
    event.preventDefault();
    activateDocument(next);
    focusActiveTab();
  };

  async function requestAPI(route, body, json = false, keepalive = false, signal) {
    const headers = {'X-ASU-Request':'1'};
    if (json) headers['Content-Type'] = 'application/json';
    const response = await fetch('/api/' + route, {
      method:body === undefined ? 'GET' : 'POST', headers, keepalive, signal,
      body:json ? JSON.stringify(body) : body
    });
    if (!response.ok) {
      const error = await response.json().catch(() => null);
      const failure = Error(error?.message || `HTTP ${response.status}`);
      failure.status = response.status;
      throw failure;
    }
    return response;
  }

  async function fileRequest(action, fields = {}) {
    const response = await requestAPI('files', {action, ...fields}, true);
    return response.status === 204 ? null : response.json();
  }

  async function openDatabaseBuffer(base, extension, content, preview = false) {
    await getSourceEditor();
    const names = new Set(documents.map(doc => doc.name));
    let name = base + '.' + extension;
    for (let suffix = 2; names.has(name); suffix++) name = base + '-' + suffix + '.' + extension;
    const doc = createDocument(name, content, {savedMarkdown:''});
    if (preview) doc.htmlPreview = true;
    activateDocument(doc);
    if (preview) htmlSourceButton.focus();
    else editor.getCodeMirror().focus();
  }

  runDatabaseButton.onclick = async () => {
    if (!editor || !activeDocument || runningDatabaseDocument) return;
    runningDatabaseDocument = runDatabaseButton.disabled = true;
    status.textContent = t('執行緊查詢…');
    try {
      const {state} = editor.getCodeMirror();
      const source = state.doc.toString();
      const response = await requestAPI('database', {action:'run-editor', source, grant:activeDocument.grant}, true);
      const result = await response.json();
      if (result.path) {
        status.textContent = t('查詢結果已儲存到 {path}', {path:result.path}) +
          (result.truncated ? ' ' + t('結果已截短。') : '');
        return;
      }
      const extension = result.format === 'text' ? 'txt' : result.format;
      await openDatabaseBuffer('query-result', extension, result.content ?? '', result.format === 'html');
      status.textContent = t(result.truncated ? '結果已截短。' : '已執行。');
    } catch (error) {
      status.textContent = error.message;
    } finally {
      runningDatabaseDocument = runDatabaseButton.disabled = false;
    }
  };

  async function runPluginCommand(command, input, grant) {
    const response = await requestAPI('plugin-commands/run', {
      plugin:command.plugin, command:command.id, input, grant,
    }, true);
    if (command.result === 'file') {
      const name = decodeURIComponent(response.headers.get('X-ASU-Filename') || 'export');
      return {name, blob:await response.blob()};
    }
    return (await response.json()).data;
  }

  function mountDocumentDiff() {
    const dialog = byId('diff-dialog'), baseline = byId('diff-baseline');
    const compare = byId('diff-compare'), result = byId('diff-result'), info = byId('diff-status');
    const mode = byId('diff-mode'), split = byId('diff-split'), merge = byId('diff-merge');
    const leftLabel = byId('diff-left-label'), rightLabel = byId('diff-right-label');
    let current, view, comparison;
    let generation = 0;
    function clearResult() {
      view?.destroy();
      view = undefined;
      split.hidden = result.hidden = true;
      result.textContent = '';
    }
    function showStatus(different) {
      info.textContent = different ? t('文件有差異。') : t('文件內容相同。');
    }
    function resetComparison() {
      generation++;
      clearResult();
      info.textContent = '';
      compare.disabled = !baseline.options.length;
    }
    function openComparison(command) {
      comparison = command;
      captureDocument();
      current = activeDocument;
      const targets = documents.filter(doc => doc.id !== current.id).map(doc => new Option(doc.name, String(doc.id)));
      if (current.grant) targets.unshift(
        new Option(t('目前文件嘅磁碟版本'), 'disk'),
        ...baselinePlugins().map(item => new Option(t(item.label), pluginBinding(item))),
      );
      baseline.replaceChildren(...targets);
      byId('diff-current').textContent = t('目前文件：{name}', {name:current.name});
      resetComparison();
      if (!targets.length) info.textContent = t('開多一份文件，或者先儲存目前文件。');
      dialog.showModal();
    }
    baseline.onchange = mode.onchange = resetComparison;
    byId('diff-close').onclick = () => dialog.close();
    dialog.addEventListener('close', resetComparison);
    dialog.querySelector('form').onsubmit = async event => {
      event.preventDefault();
      if (compare.disabled) return;
      const request = ++generation;
      const doc = current;
      const target = baseline.value;
      const label = baseline.selectedOptions[0].textContent;
      const format = mode.value;
      captureDocument();
      compare.disabled = true;
      clearResult();
      info.textContent = t('比較緊…');
      try {
        let other;
        const source = baselinePlugins().find(item => pluginBinding(item) === target);
        if (target === 'disk') other = await fileRequest('reopen', {grant:doc.grant, encoding:doc.savedEncoding});
        else if (source) other = await runPluginCommand(source, {}, doc.grant);
        else other = documents.find(item => String(item.id) === target);
        if (!other) throw Error(t('比較基準已無法取得。'));
        if (!dialog.open || generation !== request) return;
        const original = other.markdown.replace(/\r\n?/g, '\n');
        if (format === 'unified') {
          const data = await runPluginCommand(comparison, {baseline:original, text:doc.markdown});
          if (!dialog.open || generation !== request) return;
          showStatus(data.different);
          result.textContent = data.text;
          result.hidden = !data.different;
          return;
        }
        await window.aiwMarkdown.loadSourceEditor();
        if (!dialog.open || generation !== request) return;
        leftLabel.textContent = label;
        rightLabel.textContent = doc.name;
        split.hidden = false;
        view = window.asuSourceEditor.mountDiff(merge, {
          baseline:original, current:doc.markdown, language:languageFor(doc),
          baselineLabel:label, currentLabel:doc.name, applyLabel:t('將呢段套用到目前文件'),
          apply(before, changes, after) {
            if (activeDocument !== doc || editor.getMarkdown() !== before) {
              queueMicrotask(() => {
                if (!dialog.open || generation !== request) return;
                clearResult();
                info.textContent = t('目前文件已變更，請重新比較。');
              });
              return;
            }
            editor.getCodeMirror().dispatch({changes, userEvent:'input.diff'});
            storeDraft();
            showStatus(original !== after);
          },
        });
        showStatus(original !== doc.markdown);
      } catch (error) {
        if (dialog.open && generation === request) {
          clearResult();
          info.textContent = t(error.message);
        }
      } finally {
        if (dialog.open && generation === request) compare.disabled = false;
      }
    };
    return openComparison;
  }

  async function inspectFileFeatures() {
    try { apiFeatures = await (await requestAPI('features')).json(); }
    catch { apiFeatures = null; }
  }

  function updateFileControls() {
    const doc = activeDocument;
    const canReload = Boolean(doc?.grant && apiFeatures || fileSources.has(doc?.id));
    encodingPicker.value = doc?.encoding ?? defaultEncoding;
    encodingPicker.disabled = !apiFeatures || fileOperation;
    statusEncoding.textContent = encodingLabels.get(encodingPicker.value) || encodingLabels.get(defaultEncoding);
    statusEncoding.disabled = !doc || encodingPicker.disabled;
    statusLanguage.disabled = !doc || fileOperation;
    statusPosition.disabled = !doc;
    const required = doc && requiredEOL(doc.path || doc.name);
    eolPicker.value = Object.keys(lineEndings).find(key => lineEndings[key] === (required || doc?.lineEnding)) || 'lf';
    eolPicker.disabled = !doc || fileOperation || Boolean(required);
    eolPicker.title = required ? t('此副檔名會自動套用所需嘅行尾格式。') : '';
    statusEOL.value = eolPicker.value;
    statusEOL.disabled = eolPicker.disabled;
    byId('status-eol-label').title = eolPicker.title || t('行尾格式');
    open.disabled = save.disabled = rename.disabled = fileOperation;
    openWithEncoding.hidden = reloadWithEncoding.hidden = !apiFeatures;
    openWithEncoding.disabled = fileOperation;
    interfaceLanguage.disabled = fileOperation;
    reload.disabled = reloadWithEncoding.disabled = fileOperation || !canReload;
    saveAs.disabled = byId('download-document').disabled = fileOperation;
    updatePluginControls();
    elevatedSave.hidden = !apiFeatures?.elevated;
    elevatedSave.disabled = fileOperation;
    save.firstElementChild.textContent = apiFeatures?.native || (doc?.grant && apiFeatures) ? t('儲存') : t('下載 .md');
    byId('next-document').disabled = byId('previous-document').disabled = documents.length < 2;
    workspacePanel?.updateControls();
  }

  async function runFileOperation(action) {
    if (fileOperation) return;
    clearTimeout(saveTimer);
    storeDraft();
    fileOperation = true;
    updateFileControls();
    try { return await action(); }
    catch (error) { status.textContent = t('文件操作未完成：{error}', {error:error.message}); }
    finally {
      fileOperation = false;
      updateFileControls();
    }
  }

  function showEditorDialog(dialog, action) {
    dialog.querySelector('[data-dialog-cancel]').onclick = () => dialog.close();
    dialog.querySelector('form').onsubmit = event => {
      event.preventDefault();
      dialog.close();
      action();
    };
    dialog.showModal();
  }

  function ensureEditing() {
    if (activeLanguage === 'markdown' && previewMode.getAttribute('aria-pressed') === 'true') {
      editMode.click();
    }
    const view = editor.getCodeMirror();
    view.focus();
    return view;
  }

  statusPosition.onclick = () => {
    const input = byId('status-position-input');
    const {doc, selection} = editor.getCodeMirror().state;
    const line = doc.lineAt(selection.main.head);
    input.value = `${line.number}:${selection.main.head - line.from + 1}`;
    showEditorDialog(byId('status-position-dialog'), () => {
      const [row, column = 1] = input.value.split(':').map(Number);
      const view = ensureEditing();
      const target = view.state.doc.line(Math.min(view.state.doc.lines, Math.max(1, row)));
      const position = target.from + Math.min(target.length, Math.max(0, column - 1));
      view.dispatch({selection:{anchor:position}, scrollIntoView:true, userEvent:'select'});
    });
    input.select();
  };

  statusEncoding.onclick = () => {
    const choice = byId('status-encoding-action');
    choice.options[0].disabled = reloadWithEncoding.disabled;
    choice.value = reloadWithEncoding.disabled ? 'save' : 'reopen';
    showEditorDialog(byId('status-encoding-dialog'), () => {
      if (choice.value === 'reopen') reloadWithEncoding.click();
      else chooseEncoding(t('用指定編碼儲存'), activeDocument.encoding, charset => {
        activeDocument.encoding = charset;
        saveFile();
      }, {allowAuto:false});
    });
  };

  statusLanguage.onclick = () => {
    const doc = activeDocument;
    const input = byId('status-language-input');
    const detected = detectedLanguage(doc);
    input.replaceChildren(new Option(t('自動偵測（{language}）', {language:languageLabel(detected)}), ''),
      ...Object.keys(languageLabels).map(language => new Option(languageLabel(language), language)));
    input.value = doc.languageMode || '';
    showEditorDialog(byId('status-language-dialog'), async () => {
      const requested = input.value;
      try {
        if ((requested || detected) !== 'markdown' && !sourceEditor) await getSourceEditor();
        if (doc !== activeDocument || fileOperation) return;
        doc.languageMode = requested || undefined;
        activateDocument(doc, true);
      } catch (error) {
        status.textContent = error.message;
      }
    });
  };

  const statusMessages = document.querySelector('.status-messages');
  const updateStatusTooltips = () => {
    for (const message of statusMessages.children) message.title = message.textContent;
  };
  new MutationObserver(updateStatusTooltips).observe(statusMessages, {childList:true, characterData:true, subtree:true});
  updateStatusTooltips();

  byId('open-about').onclick = async () => {
    const dialog = byId('about-dialog');
    const version = byId('about-version'), platform = byId('about-platform');
    dialog.showModal();
    try {
      const response = await fetch('/release/build.json');
      if (!response.ok) throw Error();
      const build = await response.json();
      version.textContent = build.version === 'development' ? t('開發版') : build.version;
      platform.textContent = build.platform;
    } catch {
      version.textContent = t('未能取得建置資料');
      platform.textContent = '—';
    }
  };

  function confirmAction(title, message, label, action) {
    byId('confirm-dialog-title').textContent = title;
    byId('confirm-dialog-message').textContent = message;
    byId('confirm-dialog-apply').textContent = label;
    showEditorDialog(confirmDialog, action);
  }

  function updateWorkspaceGrants(changes) {
    captureDocument();
    for (const doc of documents) {
      const change = changes[doc.grant];
      if (!change) continue;
      if (!change.grant) {
        doc.grant = doc.path = doc.revision = undefined;
        doc.savedName = '';
        continue;
      }
      if (doc.name === doc.savedName) doc.name = change.name;
      doc.savedName = change.name;
      doc.grant = change.grant;
      doc.path = change.path;
      doc.lineEnding = requiredEOL(doc.path || doc.name) || doc.lineEnding;
    }
    if (languageFor(activeDocument) !== activeLanguage) activateDocument(activeDocument);
    storeDraft();
  }

  function chooseEncoding(title, initial, action, {allowAuto = true} = {}) {
    byId('encoding-dialog-title').textContent = title;
    selectedEncoding.options[0].disabled = !allowAuto;
    selectedEncoding.options[0].hidden = !allowAuto;
    selectedEncoding.value = initial;
    showEditorDialog(encodingDialog, () => action(selectedEncoding.value));
  }

  function acceptLocalFile(item) {
    const doc = documents.find(doc => doc.grant === item.grant) || createDocument(item.name, item.markdown, item);
    rememberFile(doc);
    return doc;
  }

  function updateDefaultWorkspace(result) {
    if (result.workspaceChanged) workspacePanel.refreshDefault();
    if (result.workspaceError) status.textContent = t('未能更新預設工作區：{error}', {error:result.workspaceError});
  }

  async function removeClosedWorkspaceFiles(grants) {
    if (!apiFeatures) return;
    const openGrants = [...new Set(documents.map(doc => doc.grant).filter(Boolean))];
    const closedGrants = [...new Set(grants.filter(grant => grant && !openGrants.includes(grant)))];
    if (!closedGrants.length) return;
    try {
      const response = await requestAPI('workspaces', {action:'closeFiles', grants:closedGrants, openGrants}, true);
      updateDefaultWorkspace(await response.json());
    } catch (error) {
      updateDefaultWorkspace({workspaceError:error.message});
    }
  }

  function receiveLaunchPaths() {
    let pending;
    async function poll() {
      let interval = 1000;
      try {
        const busy = () => fileOperation || workspacePanel.isBusy() || document.querySelector('dialog[open]');
        if (busy()) return;
        if (!pending) {
          const response = await requestAPI('launch', {}, true);
          if (response.status === 204) return;
          pending = await response.json();
        }
        if (busy()) return;
        const result = pending;
        pending = undefined;
        if (result.document) {
          activateDocument(acceptLocalFile(result.document), true);
          updateDefaultWorkspace(result.document);
        }
        if (result.workspace) await workspacePanel.showLaunch(result.workspace);
        if (result.error) status.textContent = t('未能開啟：{files}', {files:result.error});
        interval = 100;
      } catch (error) {
        status.textContent = t('文件操作未完成：{error}', {error:error.message});
        interval = 5000;
      } finally {
        setTimeout(poll, interval);
      }
    }
    poll();
  }

  function openFile(encoding = 'auto') {
    if (!apiFeatures?.native) {
      browserOpenEncoding = encoding;
      file.click();
      return;
    }
    runFileOperation(async () => {
      const result = await fileRequest('open', {encoding});
      if (!result) return;
      let lastOpened;
      for (const item of result.documents) lastOpened = acceptLocalFile(item);
      if (lastOpened) activateDocument(lastOpened, true);
      updateDefaultWorkspace(result);
      if (result.failures?.length) status.textContent = t('未能開啟：{files}', {files:result.failures.join(', ')});
    });
  }

  async function decodeFile(source, encoding) {
    if (apiFeatures) return (await requestAPI('decode?encoding=' + encodeURIComponent(encoding), source)).json();
    return {markdown:await source.text(), encoding:defaultEncoding};
  }

  function reloadFile(charset) {
    const doc = activeDocument;
    captureDocument();
    if (doc.markdown !== doc.savedMarkdown || doc.lineEnding !== doc.savedLineEnding) {
      confirmAction(t('重新載入文件？'), t('重新載入「{name}」會取代未儲存嘅內容。', {name:doc.name}), t('重新載入'), () => reloadDocument(doc, charset));
      return;
    }
    reloadDocument(doc, charset);
  }

  function reloadDocument(doc, charset) {
    const previousMarkdown = doc.markdown;
    runFileOperation(async () => {
      const data = doc.grant && apiFeatures
        ? await fileRequest('reopen', {grant:doc.grant, encoding:charset})
        : await decodeFile(fileSources.get(doc.id), charset);
      captureDocument();
      if (!documents.includes(doc) || doc.markdown !== previousMarkdown) throw Error(t('文件已再修改，請重新載入。'));
      doc.markdown = doc.savedMarkdown = data.markdown.replace(/\r\n?/g, '\n');
      doc.savedLineEnding = detectLineEnding(data.markdown);
      doc.lineEnding = requiredEOL(doc.path || doc.name) || doc.savedLineEnding;
      doc.encoding = doc.savedEncoding = data.encoding;
      if (data.path) doc.path = data.path;
      if (data.revision) doc.revision = data.revision;
      rememberFile(doc);
      viewStates.delete(doc.id);
      if (doc === activeDocument) {
        editor.setMarkdown(doc.markdown, false);
        editor.clearUndoRedo();
        editor.refreshPreviewer();
      }
      storeDraft();
    });
  }

  function requiredEOL(name) {
    if (/\.(?:bat|cmd)$/i.test(name)) return '\r\n';
    if (/\.sh$/i.test(name)) return '\n';
    return '';
  }

  function diskText(doc, name = doc.path || doc.name) {
    const ending = requiredEOL(name) || doc.lineEnding;
    return ending === '\n' ? doc.markdown : doc.markdown.replaceAll('\n', ending);
  }

  function detectLineEnding(text) {
    return text.match(/\r\n|\r|\n/)?.[0] || '\n';
  }

  async function downloadDocument(doc) {
    const snapshot = {...doc};
    if (!apiFeatures && snapshot.encoding !== defaultEncoding) throw Error(t('請用 Go 發行版轉換編碼。'));
    const name = snapshot.name.trim().replace(/[<>:"/\\|?*\u0000-\u001f]/g, '_') || defaultName;
    const data = apiFeatures
      ? await (await requestAPI('encode?encoding=' + encodeURIComponent(snapshot.encoding), diskText(snapshot, name))).blob()
      : new Blob([diskText(snapshot, name)], {type:'text/plain;charset=utf-8'});
    downloadFile(data, name);
    storeDraft();
    status.textContent = t('已要求瀏覽器下載 {name}', {name});
  }

  function downloadFile(data, name) {
    const link = document.createElement('a');
    const url = URL.createObjectURL(data);
    link.href = url;
    link.download = name;
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  function pluginBinding(command) {
    return command.binding || 'plugin:' + command.plugin + ':' + command.id;
  }

  function baselinePlugins() {
    return pluginCommands.filter(command => command.workflow === 'context' && command.result === 'document');
  }

  function pluginEnabled(command) {
    const doc = activeDocument;
    if (fileOperation || !doc || command.language && command.language !== languageFor(doc)) return false;
    if (command.workflow === 'outline') return !scanningSymbols && Boolean(symbolLanguage());
    if (command.workflow === 'compare') return Boolean(doc.grant || documents.length > 1);
    return true;
  }

  function updatePluginControls() {
    for (const [button, command] of pluginButtons) button.disabled = !pluginEnabled(command);
  }

  function mountPluginMenus({openComparison, databasePanel}) {
    for (const command of pluginCommands) {
      const {menu, workflow} = command;
      if (!menu || menu === 'text-tools') continue;
      const id = pluginBinding(command);
      const label = t(command.label);
      const run = () => {
        if (!pluginEnabled(command)) return;
        if (workflow === 'compare') openComparison(command);
        else if (workflow === 'outline') scanSourceOutline(true, command);
        else if (workflow === 'database') databasePanel.open(command.driver);
        else if (workflow === 'text') macros.commands(true).find(entry => entry.id === 'text-tool.' + id)?.run();
        else executeDocumentPlugin(command);
      };
      if (menu === 'palette') {
        if (workflow === 'text') continue;
        palettePluginCommands.push({id, label, category:t('工具'), command, run});
        continue;
      }
      const panel = [...menuBar.querySelectorAll('[data-plugin-menu]')].find(item => item.dataset.pluginMenu === menu);
      if (!panel || byId(id)) continue;
      const button = document.createElement('button');
      button.type = 'button';
      button.id = id;
      button.textContent = label;
      button.onclick = () => {
        closeAppMenu(button.closest('.app-menu'));
        run();
      };
      pluginButtons.set(button, command);
      panel.append(button);
    }
    updatePluginControls();
  }

  function executeDocumentPlugin(command) {
    captureDocument();
    const doc = activeDocument;
    const {markdown, name, grant} = doc;
    return runFileOperation(async () => {
      if (command.result === 'file') status.textContent = t('匯出緊 {name}…', {name});
      const input = command.input === 'none' ? {} : {text:markdown, name, language:languageFor(doc)};
      const result = await runPluginCommand(command, input, grant);
      if (command.result === 'file') {
        if (!result.blob.size) throw Error(t('匯出檔案冇內容。'));
        downloadFile(result.blob, result.name);
        status.textContent = t('已要求瀏覽器下載 {name}', {name:result.name});
      } else if (command.result === 'text' && activeDocument === doc && editor.getMarkdown() === markdown) {
        const view = editor.getCodeMirror();
        view.dispatch({changes:{from:0, to:view.state.doc.length, insert:result.text}, userEvent:'input.plugin'});
        storeDraft();
      } else {
        await openDatabaseBuffer(command.id, command.result === 'text' ? 'txt' : 'json',
          command.result === 'text' ? result.text : JSON.stringify(result, null, 2));
      }
    });
  }

  function saveFile(saveAsFile = false, elevated = false, download = false, doc = activeDocument) {
    captureDocument();
    const snapshot = {...doc};
    return runFileOperation(async () => {
      const action = saveAsFile || !snapshot.grant ? 'saveAs' : 'save';
      if (download || !apiFeatures || (action === 'saveAs' && !apiFeatures.native)) { await downloadDocument(doc); return; }
      const result = await fileRequest(action, {...snapshot, markdown:diskText(snapshot), elevated});
      if (!result || !documents.includes(doc)) return;
      captureDocument();
      doc.grant = result.grant;
      doc.path = result.path;
      doc.revision = result.revision;
      doc.savedName = result.name;
      doc.savedEncoding = result.encoding;
      doc.savedLineEnding = result.lineEnding || snapshot.lineEnding;
      doc.lineEnding = requiredEOL(result.path || result.name) || doc.lineEnding;
      doc.savedMarkdown = snapshot.markdown;
      if (action === 'saveAs' && doc.name === snapshot.name) doc.name = result.name;
      rememberFile(doc);
      if (activeDocument === doc && languageFor(doc) !== activeLanguage) activateDocument(doc);
      clearTimeout(saveTimer);
      storeDraft();
      if (status.textContent === t('就緒')) status.textContent = t('已儲存 {name}', {name:result.name});
      updateDefaultWorkspace(result);
      if (action === 'saveAs' && snapshot.grant !== doc.grant) {
        await removeClosedWorkspaceFiles([snapshot.grant]);
      }
      return true;
    });
  }

  function renameFile(doc, name) {
    name = name.trim();
    if (!name) return;
    runFileOperation(async () => {
      if (doc.grant && apiFeatures) {
        const grant = doc.grant;
        const result = await fileRequest('rename', {name, grant, revision:doc.revision, encoding:doc.encoding});
        if (!result || !documents.includes(doc)) return;
        doc.grant = result.grant;
        doc.path = result.path;
        doc.revision = result.revision;
        doc.savedName = result.name;
        rememberFile(doc);
      }
      doc.name = name;
      doc.lineEnding = requiredEOL(doc.path || doc.name) || doc.lineEnding;
      if (activeDocument === doc && languageFor(doc) !== activeLanguage) activateDocument(doc);
      storeDraft();
    });
  }

  fresh.onclick = () => activateDocument(createBlankDocument(), true);
  byId('next-document').onclick = () => switchDocument(1);
  byId('previous-document').onclick = () => switchDocument(-1);
  for (const item of menuBar.querySelectorAll('[data-toolbar-action], [data-toolbar-right-action]')) {
    const rightAction = item.dataset.toolbarRightAction;
    item.onclick = () => (rightAction ? editor.toolbarRight : editor.toolbar).onClick(undefined, rightAction || item.dataset.toolbarAction);
  }
  open.onclick = () => openFile();
  openWithEncoding.onclick = () => chooseEncoding(t('指定編碼開啟'), 'auto', openFile);
  reload.onclick = () => reloadFile(activeDocument.encoding);
  reloadWithEncoding.onclick = () => chooseEncoding(t('指定編碼重新載入'), activeDocument.encoding, reloadFile);
  save.onclick = () => saveFile();
  saveAs.onclick = () => saveFile(true);
  elevatedSave.onclick = () => saveFile(false, true);
  rename.onclick = () => {
    captureDocument();
    const doc = activeDocument;
    renameInput.value = doc.name;
    showEditorDialog(renameDialog, () => renameFile(doc, renameInput.value));
    renameInput.select();
  };
  byId('download-document').onclick = () => saveFile(false, false, true);
  encodingPicker.onchange = () => { activeDocument.encoding = encodingPicker.value; storeDraft(); };
  function changeLineEnding(event) {
    activeDocument.lineEnding = lineEndings[event.target.value];
    storeDraft();
  }
  eolPicker.onchange = statusEOL.onchange = changeLineEnding;
  file.onchange = () => {
    const selected = [...file.files];
    file.value = '';
    const encoding = browserOpenEncoding;
    runFileOperation(async () => {
      const results = await Promise.allSettled(selected.map(item => decodeFile(item, encoding)));
      let lastOpened;
      const failed = [];
      results.forEach((result, index) => {
        const source = selected[index];
        if (result.status === 'fulfilled') {
          lastOpened = createDocument(source.name, result.value.markdown, result.value);
          fileSources.set(lastOpened.id, source);
        } else {
          failed.push(source.name + '：' + result.reason.message);
        }
      });
      if (lastOpened) activateDocument(lastOpened, true);
    if (failed.length) status.textContent = t('未能開啟：{files}', {files:failed.join(', ')});
    });
  };
  byId('open-diagram').onclick = () => openCanvas();
  byId('mermaid-template').onchange = event => {
    const diagram = templates[event.target.value];
    event.target.value = '';
    if (!diagram) return;
    if (previewMode.getAttribute('aria-pressed') === 'true') editMode.click();
    const view = editor.getCodeMirror();
    const end = view.state.selection.main.to;
    const fence = String.fromCharCode(96).repeat(3);
    const snippet = '\n\n' + fence + 'mermaid\n' + diagram + '\n' + fence + '\n\n';
    view.dispatch({changes:{from:end, insert:snippet}, selection:{anchor:end + snippet.length}});
    view.focus();
  };
  window.addEventListener('pagehide', () => {
    storeDraft();
    if (activeDocument?.grant) {
      requestAPI('recent', {action:'position', grant:activeDocument.grant, line:documentLine(activeDocument)}, true, true).catch(() => {});
    }
  });
  document.addEventListener('selectionchange', () => {
    if (!activeDocument?.grant || !root.contains(document.activeElement)) return;
    clearTimeout(recentPositionTimer);
    const doc = activeDocument;
    recentPositionTimer = setTimeout(() => {
      if (activeDocument !== doc || !doc.grant) return;
      const line = documentLine(doc);
      const position = `${doc.grant}:${line}`;
      if (position === lastRecentPosition) return;
      lastRecentPosition = position;
      rememberFile(doc, 'position', line);
    }, 400);
  });

  function searchDocument(text) {
    if (activeLanguage !== 'markdown') { sourceEditor.search(text); return; }
    if (previewMode.getAttribute('aria-pressed') === 'true') {
      editMode.click();
    }
    const selector = '.cherry-searcher__search-row .cherry-searcher__input';
    if (!root.querySelector(selector)?.getClientRects().length) {
      editor.toolbarRight.onClick(undefined, 'search');
    }
    const input = root.querySelector(selector);
    if (!input) return;
    if (text) {
      input.value = text;
      input.dispatchEvent(new Event('input', {bubbles:true}));
    }
    input.focus();
  }

  function mountCommandPalette(zoomCommands) {
    const launcher = byId('open-command-palette');
    const quickLauncher = byId('quick-open');
    const openDocumentResult = doc => ({
      label:doc.name, detail:doc.path, category:t('已開啟文件'), keywords:'tab file document quick open',
      run: () => activateDocument(doc),
    });
    const keywords = {
      'new-document': 'new document 新建 文档', 'open-document': 'open file 檔案 文件 打开',
      'save-document': 'save 儲存 保存', 'save-as-document': 'save as 另存为',
      'rename-document': 'rename file 重命名', 'download-document': 'download 下载',
      'reload-document': 'reload reopen 重新加载', 'reload-with-encoding': 'reload reopen encoding 编码',
      'open-with-encoding': 'open encoding charset 编码', 'save-elevated': 'save admin 管理员',
      'toggle-outline': 'outline headings 大纲 標題 标题', 'toggle-workspace': 'workspace explorer 文件树',
      'toggle-line-numbers': 'line numbers gutter 行号 行番号',
      'create-workspace': 'new workspace', 'open-workspace-folder': 'open folder directory 打开文件夹',
      'menu-shortcut-settings': 'settings shortcuts keyboard keybindings 快捷键',
      'open-display-settings': 'font typography appearance zoom 字型 字号 字体 缩放',
      'open-text-tools': 'text tools formatting convert 字符轉換 字符转换',
      'open-database': 'database SQL PostgreSQL MySQL SQLite Redis MongoDB 查詢 查询 資料庫 数据库',
      'run-database-document': 'database SQL execute query Redis MongoDB 執行 查詢',
      'open-ai-translation': 'ai translate translation 翻譯 翻译 英語 日語 中文 廣東話',
      'open-ai-writing': 'ai writing assistant proofread rewrite summarize 校對 校对 潤色 润色 續寫 续写 草稿 摘要',
      'open-about': 'about version help license copyright 關於 关于 授權 版本',
      'open-diff': 'diff compare changes 比較 差异', 'scan-source-outline': 'ctags symbols outline tags 符号 大纲',
      'macro-record': 'macro record 錄製巨集 录制宏', 'macro-stop': 'macro stop 停止巨集',
      'macro-play-last': 'macro replay 重播巨集', 'macro-manage': 'macro manage 管理巨集',
      'quick-open': 'quick open recent files history 最近文件',
      'next-document': 'next tab document', 'previous-document': 'previous tab document',
      undo: 'undo 撤销', redo: 'redo 重做', search: 'find search replace 查找 替换',
      fullScreen: 'zen 禪 全屏 fullscreen', editOnly: 'edit 编辑', previewOnly: 'preview 预览', 'edit&preview': 'split 分屏 双栏',
    };
    const listCommands = (all = false) => {
        const commands = [...menuBar.querySelectorAll('.app-menu-panel button')]
          .filter(button => all || (!button.disabled && !button.hidden))
          .map(button => ({
            id:button.id || button.dataset.toolbarAction || button.dataset.toolbarRightAction || button.dataset.menuMode,
            button,
            label: (button.querySelector('span') || button).textContent.trim(),
            category: button.closest('.app-menu').querySelector('summary').textContent,
            keywords: keywords[button.id || button.dataset.toolbarAction || button.dataset.toolbarRightAction || button.dataset.menuMode],
            run: () => button.click(),
          }));
        if (all || activeLanguage === 'markdown') {
          commands.push({id:'open-diagram', label:t('圖形畫布'), category:t('檢視'), keywords:'mermaid diagram canvas archyne', run: () => byId('open-diagram').click()});
        }
        commands.push({id:'status-position', button:statusPosition, label:t('跳到指定行…'), category:t('檢視'), keywords:'go to line column 行號', run: () => statusPosition.click()});
        commands.push({id:'document-language', label:t('切換語言模式…'), category:t('檢視'), keywords:'language mode syntax 語法', run: () => statusLanguage.click()});
        for (const button of document.querySelectorAll('.terminal-actions button')) {
          if (all || (!byId('terminal-panel').hidden && !button.disabled)) {
            commands.push({id:button.id, label:button.textContent.trim(), category:t('終端機'), run:() => button.click()});
          }
        }
        for (const option of theme.options) {
          commands.push({id:'theme.' + option.value, label:t('主題：{name}', {name:option.text}), category:t('設定'), keywords:'theme 主题', run: () => {
            theme.value = option.value;
            theme.dispatchEvent(new Event('change'));
          }});
        }
        return [...commands, ...palettePluginCommands.filter(entry => all || pluginEnabled(entry.command)), ...zoomCommands(all), ...macros.commands(all)];
    };
    window.asuCommands.mountCommandPalette({
      launcher,
      quickLauncher,
      commands: () => listCommands().filter(command => command.id !== launcher.id),
      documents: () => documents.map(openDocumentResult),
      refreshRecentFiles,
      recentDocuments: () => {
        const openGrants = new Set(documents.map(doc => doc.grant).filter(Boolean));
        const openTabs = [...documents].sort((a, b) => Number(a === activeDocument) - Number(b === activeDocument) ||
          (tabVisits.get(b.id) || 0) - (tabVisits.get(a.id) || 0));
        const recent = recentFiles.filter(file => !openGrants.has(file.grant)).map(file => {
          const detail = file.line ? `${file.path}:${file.line}` : file.path;
          return {label:file.name, detail, category:t('最近文件'), run: () => runFileOperation(async () => {
            const alreadyOpen = documents.find(doc => doc.grant === file.grant);
            if (alreadyOpen) { activateDocument(alreadyOpen); return; }
            const result = await fileRequest('openRecent', {grant:file.grant, encoding:'auto'});
            if (result) {
              activateDocument(acceptLocalFile(result), true, file.line || 0);
              updateDefaultWorkspace(result);
            }
          })};
        });
        return [...openTabs.map(openDocumentResult), ...recent];
      },
      searchDocument,
    });
    return listCommands;
  }

  function markdownShortcutCommands(cherry) {
    const mac = applePlatform ? 'Meta' : 'Ctrl';
    const viewFocused = event => activeLanguage === 'markdown' && editor.getCodeMirror().contentDOM.contains(event.target);
    const native = [
      ['indent-left', 1, mac + '+['], ['indent-right', 2, mac + '+]'],
      ['duplicate-line', 3, mac + '+Shift+D'], ['insert-line-below', 4, mac + '+Enter'],
      ['move-line-up', 6, applePlatform ? 'Ctrl+Meta+ArrowUp' : 'Ctrl+Shift+ArrowUp'],
      ['move-line-down', 7, applePlatform ? 'Ctrl+Meta+ArrowDown' : 'Ctrl+Shift+ArrowDown'],
      ['delete-line', 8, 'Ctrl+Shift+K'], ['select-word-left', 9, 'Ctrl+Shift+ArrowLeft'],
      ['select-word-right', 10, 'Ctrl+Shift+ArrowRight'],
      ['delete-word-backward', 11, applePlatform ? 'Alt+Backspace' : 'Ctrl+Backspace'],
      ['select-line-cursors', 14, mac + '+Shift+L'],
    ].map(([id, label, nativeKey]) => ({
      id:'markdown.' + id, label:cherry.locale['shortcutStatic' + label], category:t('編輯指令'),
      nativeKey, accepts:viewFocused, repeat:true, editorBinding:true,
      defaultKeys:[nativeKey],
    }));
    const tools = new Map();
    for (const [key, binding] of Object.entries(cherry.toolbar.shortcutKeyMap || {})) {
      const hookName = typeof binding === 'string' ? binding : binding.hookName;
      const alias = typeof binding === 'string' ? key : binding.aliasName || '';
      const hook = cherry.toolbar.menus.hooks[hookName];
      if (!hook || ['undo', 'redo', 'search', 'fullScreen', 'shortcutKey'].includes(hookName)) continue;
      const id = 'markdown.' + hookName + (alias && alias !== hookName ? '.' + alias : '');
      const label = cherry.locale[alias] || cherry.locale[hookName] || alias || hookName;
      if (!tools.has(id)) {
        tools.set(id, {id, label, category:t('Markdown 指令'), defaultKeys:[], editorBinding:true,
          accepts:viewFocused, run:event => hook.fire(event, alias)});
      }
      const strokes = key.split('-').map(part => part.replace(/^Control$/, 'Ctrl')
        .replace(/^Key([A-Z])$/, '$1').replace(/^Digit([0-9])$/, '$1')
        .replace(/^BracketLeft$/, '[').replace(/^BracketRight$/, ']')
        .replace(/^Slash$/, '/').replace(/^Backslash$/, '\\')
        .replace(/^Comma$/, ',').replace(/^Period$/, '.')
        .replace(/^Semicolon$/, ';').replace(/^Quote$/, "'")
        .replace(/^Minus$/, '-').replace(/^Equal$/, '='));
      const shortcut = strokes.join('+');
      tools.get(id).defaultKeys.push(shortcut === 'Ctrl+M' ? 'Ctrl+M M' : shortcut);
      delete cherry.toolbar.shortcutKeyMap[key];
    }
    for (const [name, hook] of Object.entries(cherry.toolbar.menus.hooks)) {
      const id = 'markdown.' + name;
      const label = cherry.locale[name] || hook.dom?.title;
      if (!label || !hook.dom || tools.has(id) || ['undo', 'redo', 'search', 'fullScreen', 'shortcutKey'].includes(name)) continue;
      tools.set(id, {id, label, category:t('Markdown 指令'), defaultKeys:[], accepts:viewFocused,
        run:() => hook.dom.click()});
    }
    return [...native, ...tools.values()];
  }

  const {loadMarkdown, mountEditor, addEditorModes} = window.aiwMarkdown;
  const shortcutConfig = requestAPI('shortcuts').then(response => response.json())
    .then(keys => ({keys, error:''})).catch(error => ({keys:{}, error:error.message}));
  Promise.all([loadMarkdown(), inspectFileFeatures(), draftCache.load(), shortcutConfig]).then(async ([, , cached, shortcutSettings]) => {
    activeDocument = restoreDocuments();
    const hasBrowserSession = Boolean(storedSession);
    restoreDiskDrafts(cached);
    if (!hasBrowserSession && cached.drafts.length) {
      const recovered = documents.find(doc => doc.cacheId === cached.active) || documents.find(isDirty);
      if (recovered && !isDirty(activeDocument) && !activeDocument.grant) {
        documents.splice(documents.indexOf(activeDocument), 1);
        activeDocument = recovered;
      }
    }
    rememberFile(activeDocument);
    tabVisits.set(activeDocument.id, ++tabVisitOrder);
    const measure = () => {
      const header = document.querySelector('.document-bar').offsetHeight;
      const footer = document.querySelector('footer').offsetHeight;
      const terminalHeight = byId('terminal-panel').hidden ? 0 : byId('terminal-panel').offsetHeight + 8;
      workspace.style.setProperty('--editor-height', Math.max(terminalHeight ? 180 : 260, window.innerHeight - header - tabs.offsetHeight - footer - terminalHeight - 12) + 'px');
    };
    measure();
    cherry = mountEditor(root, languageFor(activeDocument) === 'markdown' ? activeDocument.markdown : '',
      'var(--editor-height)', changed, () => openCanvas(undefined, {newBlock:true}));
    root.append(sourcePanel);
    editor = editorFacade();
    trackCursorStatus(cherry.getCodeMirror());
    applyTheme();
    root.querySelector('[contenteditable=true]')?.setAttribute('aria-label', t('Markdown 內容'));
    const {toolbar, setMode} = addEditorModes(root, cherry, modes, menuBar, mode => {
      activeDocument.viewMode = mode;
      storeDraft();
    });
    setMarkdownView = setMode;
    const language = languageFor(activeDocument);
    if (language !== 'markdown') {
      await getSourceEditor();
      sourceEditor.view.setState(sourceEditor.state(activeDocument.markdown, language));
    }
    setLanguage(language);
    if (language === 'markdown') setMarkdownView(activeDocument.viewMode || 'editOnly');
    workspacePanel = window.asuWorkspace.mountWorkspace({
      request: async fields => {
        const response = await requestAPI('workspaces', fields, true);
        return response.status === 204 ? null : response.json();
      },
      confirm:confirmAction,
      showDialog:showEditorDialog,
      openDocument: item => activateDocument(acceptLocalFile(item), true),
      currentGrant: () => activeDocument?.grant,
      openGrants: () => documents.map(doc => doc.grant).filter(Boolean),
      updateGrants:updateWorkspaceGrants,
      native:apiFeatures?.native,
      narrow,
      onShow: () => {
        if (narrow.matches) {
          setOutlineOpen(false);
          writer?.hide(false);
        }
      },
    });
    const zoomCommands = window.asuDisplay.mountDisplaySettings(root, () => editor.getCodeMirror().requestMeasure(),
      async () => (await requestAPI('fonts')).json());
    const registeredCommands = await requestAPI('plugin-commands').then(response => response.json()).catch(() => []);
    pluginCommands = registeredCommands || [];
    const databasePanel = window.asuDatabase.mount({
      request: (fields, signal) => requestAPI('database', fields, fields !== undefined, false, signal),
      openQuery: (extension, source) => openDatabaseBuffer('query', extension, source)
        .catch(error => { status.textContent = error.message; }),
      canChooseFile: apiFeatures?.native,
      commands:pluginCommands,
    });
    window.asuTerminal.mount({
      getGrant:() => activeDocument?.grant,
      request:async fields => (await requestAPI('terminal/sessions', fields, true)).json(),
      requestProfiles:async fields => (await requestAPI('terminal/profiles', fields, fields !== undefined)).json(),
      onLayout:() => {
        measure();
        editor.getCodeMirror().requestMeasure();
      },
      restoreFocus:() => editor.getCodeMirror().focus(),
    });
    const textPlugins = pluginCommands.filter(command => command.workflow === 'text').map(command => ({
      id:pluginBinding(command),
      label:t(command.label),
      keywords:command.plugin + ' ' + command.id,
      option:command.options ? {
        label:t(command.optionLabel || '選項'),
        choices:Object.fromEntries(Object.entries(command.options)
          .sort(([a],[b]) => Number(b === command.defaultOption) - Number(a === command.defaultOption))
          .map(([id, label]) => [id, t(label)])),
      } : undefined,
      transform:async (text, option) => (await runPluginCommand(command, {text, option})).text,
    }));
    macros = window.asuMacros.mountMacros({
      getView: () => editor.getCodeMirror(),
      getDocument: () => activeDocument,
      ensureEditing,
      showDialog:showEditorDialog,
      confirm:confirmAction,
      textPlugins,
    });
    window.asuTranslation.mount({
      getView: () => editor.getCodeMirror(),
      getDocument: () => activeDocument,
      ensureEditing,
      request: async (fields, signal) => (await requestAPI('translate', fields, true, false, signal)).json(),
    });
    writer = window.asuWriting.mount({
      editorRoot:root,
      getView: () => editor.getCodeMirror(),
      getDocument: () => activeDocument,
      getLanguage: () => activeLanguage,
      renderMarkdown: markdown => cherry.engine.makeHtml(markdown),
      ensureEditing,
      onShow: () => {
        setOutlineOpen(false);
        if (narrow.matches) workspacePanel.hide();
      },
      showOutline: () => setOutlineOpen(true),
      showDialog:showEditorDialog,
      readBudget: async signal => (await requestAPI('ai-write', undefined, false, false, signal)).json(),
      request: (fields, signal) => requestAPI('ai-write', fields, true, false, signal),
    });
    mountPluginMenus({openComparison:mountDocumentDiff(), databasePanel});
    const listCommands = mountCommandPalette(zoomCommands);
    const markdownCommands = markdownShortcutCommands(cherry);
    window.asuEditorShortcuts.mount({
      commands:all => [
        ...listCommands(all).map(command => ({
          ...command, editorBinding:['undo', 'redo', 'search'].includes(command.id),
          accepts:command.id === 'run-database-document' ? event => editor.getCodeMirror().contentDOM.contains(event.target)
            : ['undo', 'redo', 'search'].includes(command.id) ? event => !event.target.closest?.('.terminal-pane') : undefined,
        })),
        ...(all || activeLanguage === 'markdown' ? markdownCommands : []),
      ],
      defaults:{
        ...Object.fromEntries(markdownCommands.map(command => [command.id, command.defaultKeys])),
        undo:[applePlatform ? 'Meta+Z' : 'Ctrl+Z'],
        redo:applePlatform ? ['Meta+Shift+Z', 'Meta+Y'] : ['Ctrl+Y', 'Ctrl+Shift+Z'],
        search:[applePlatform ? 'Meta+F' : 'Ctrl+F'],
        'new-document':['Ctrl+N'], 'open-document':['Ctrl+O'], 'quick-open':['Ctrl+E'],
        'save-document':applePlatform ? ['Meta+S', 'Ctrl+S'] : ['Ctrl+S'],
        'close-document':['Ctrl+W'], 'quit-editor':['Ctrl+Q'], 'shortcut-prefix':['Ctrl+M'],
        'toggle-terminal':['Ctrl+J'], 'menu-shortcut-settings':['Ctrl+/'],
        'run-database-document':applePlatform ? ['Meta+Enter', 'Ctrl+Enter'] : ['Ctrl+Enter'],
        'open-command-palette':applePlatform ? ['Meta+Shift+P', 'Ctrl+Shift+P'] : ['Ctrl+Shift+P'],
        'next-document':['Ctrl+Tab', 'Alt+PageDown'], 'previous-document':['Ctrl+Shift+Tab', 'Alt+PageUp'],
        'status-position':['Ctrl+G'],
        'toggle-outline':[applePlatform ? 'Ctrl+Shift+O' : 'Ctrl+Alt+O'],
        'toggle-workspace':[applePlatform ? 'Ctrl+Shift+W' : 'Ctrl+Alt+W'],
        'cursor-j':['Alt+J'], 'cursor-i':['Alt+I'], 'cursor-k':['Alt+K'], 'cursor-l':['Alt+L'],
        'cursor-h':['Alt+H'], 'cursor-d':['Alt+D'],
      },
      getView:() => editor.getCodeMirror(),
      initial:shortcutSettings,
      request:async fields => (await requestAPI('shortcuts', fields, true)).json(),
    });
    const resize = new ResizeObserver(() => {
      measure();
      if (toolbar?.offsetHeight) root.style.setProperty('--task-toolbar-height', toolbar.offsetHeight + 'px');
    });
    resize.observe(document.querySelector('.document-bar'));
    resize.observe(tabs);
    resize.observe(document.querySelector('footer'));
    if (toolbar) resize.observe(toolbar);
    window.addEventListener('resize', measure);
    window.aiwTaskDiagram.observePreview(root, openCanvas);
    fresh.disabled = open.disabled = save.disabled = false;
    menuBar.inert = false;
    storeDraft();
    scanSourceOutlineAutomatically();
    if (apiFeatures?.launch) receiveLaunchPaths();
  }).catch(error => { status.textContent = t('編輯器啟動失敗。{error}', {error:error.message}); });
})();
