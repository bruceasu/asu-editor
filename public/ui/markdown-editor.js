(() => {
  const {language, t} = window.asuI18n;
  const japaneseCherry = {
    bold:'太字', italic:'斜体', underline:'下線', strikethrough:'取り消し線', sub:'下付き文字',
    sup:'上付き文字', ruby:'ルビ', pinyin:'ピンイン', color:'文字色と背景色', size:'文字サイズ',
    small:'小', medium:'中', large:'大', superLarge:'特大',
    header:'見出し', h1:'見出し 1', h2:'見出し 2', h3:'見出し 3', h4:'見出し 4', h5:'見出し 5',
    list:'リスト', ol:'番号付きリスト', ul:'箇条書き', checklist:'チェックリスト', quote:'引用',
    detail:'折りたたみ', summary:'概要', complement:'補足', panel:'パネル', timeline:'タイムライン',
    timelineTitle:'タイムライン', timelineStatusDone:'完了', timelineStatusDoing:'進行中',
    timelineStatusTodo:'未着手', timelineStatusMilestone:'マイルストーン', timelineStatusError:'エラー',
    insert:'挿入', link:'リンク', hr:'水平線', br:'改行', classicBr:'従来の改行', normalBr:'通常の改行',
    code:'コード', inlineCode:'インラインコード', codeBlock:'コードブロック', codeTheme:'コードのテーマ',
    formula:'数式', insertFormula:'数式を挿入', inlineMath:'インライン数式', mathBlock:'数式ブロック',
    toc:'目次', table:'表', quickTable:'表を挿入', graph:'グラフ',
    lineTable:'折れ線グラフ', barTable:'棒グラフ', radarTable:'レーダーチャート', mapTable:'地図',
    heatmapTable:'ヒートマップ', sankeyTable:'サンキー図', pieTable:'円グラフ', scatterTable:'散布図',
    proTable:'グラフ', 'line-table':'折れ線グラフ', 'bar-table':'棒グラフ',
    'radar-table':'レーダーチャート', 'map-table':'地図',
    insertFlow:'フローチャートを挿入', insertSeq:'シーケンス図を挿入', insertState:'状態遷移図を挿入',
    insertClass:'クラス図を挿入', insertPie:'円グラフを挿入', insertGantt:'ガントチャートを挿入',
    deleteColumn:'列を削除', deleteRow:'行を削除', addRow:'行を追加', addCol:'列を追加',
    moveRow:'行を移動', moveCol:'列を移動', mermaidSource:'ソース', mermaidPreview:'プレビュー',
    undo:'元に戻す', redo:'やり直す', fullScreen:'禅モード', copy:'コピー', edit:'編集',
    close:'閉じる', save:'保存', cancel:'キャンセル', settings:'設定',
    search:'検索と置換', searchOnly:'検索', searchFor:'検索する文字列', searchClear:'クリア',
    replaceWith:'置換後の文字列', previousMatch:'前の一致', nextMatch:'次の一致', replace:'置換',
    replaceAll:'すべて置換', selectAllMatches:'一致箇所をすべて選択', regExpSearch:'正規表現',
    caseSensitiveSearch:'大文字と小文字を区別', wholeWordSearch:'単語全体に一致',
    matchesFoundText:'件一致', toggleReplace:'置換欄を切り替え',
    shortcutKeySetting:'キーボードショートカット', customShortcut:'カスタムショートカット',
    staticShortcut:'組み込みショートカット', shortcutStaticTitle:'変更できないショートカット',
    editShortcutKeyConfigTip:'ショートカット欄をダブルクリックするか、編集ボタンを押してください',
    editingShortcutKeyConfigTip:'Enter で保存、Backspace で追加したキーを削除',
    staticShortcutTip:'組み込みショートカットは変更できません',
    disabledShortcutTip:'ショートカットは現在無効です',
    disableShortcut:'ショートカットをすべて無効にする', enableShortcut:'ショートカットをすべて有効にする',
    recoverShortcut:'既定の設定に戻す', leftMouseButton:'マウスの左ボタン',
    shortcutStatic1:'行を左にインデント', shortcutStatic2:'行を右にインデント',
    shortcutStatic3:'行を複製', shortcutStatic4:'下に空行を挿入', shortcutStatic5:'上に空行を挿入',
    shortcutStatic6:'行を上に移動', shortcutStatic7:'行を下に移動', shortcutStatic8:'行を削除',
    shortcutStatic9:'左の単語を選択', shortcutStatic10:'右の単語を選択', shortcutStatic11:'単語を削除',
    shortcutStatic12:'括弧内を選択', shortcutStatic13:'複数カーソルを追加',
    shortcutStatic14:'テキストブロックの各行を選択', shortcutStatic15:'検索',
    shortcutStatic16:'一致する単語をすべて選択', shortcutStatic17:'元に戻す', shortcutStatic18:'やり直す',
    pastePlain:'プレーンテキストとして貼り付け', pasteMarkdown:'Markdown として貼り付け',
    colorPickerText:'文字色', colorPickerBackground:'背景色', colorPickerClear:'色をクリア',
    colorPickerRecentColors:'最近使った色', colorPickerPresetColors:'定義済みの色',
    cursorPosition:'カーソル位置', wordCount:'文字・単語数', wordCountImg:'画像',
    wordCountCode:'コード', wordCountChinese:'中国語', wordCountEnglish:'英単語',
    wordCountNumber:'数字', wordCountSymbol:'記号',
  };
  let markdownLoad;
  let sourceLoad;
  function asset(tag, property, url) {
    return new Promise((resolve, reject) => {
      const element = document.createElement(tag);
      if (tag === 'link') element.rel = 'stylesheet';
      element[property] = url;
      element.onload = resolve;
      element.onerror = () => { element.remove(); reject(Error(t('无法加载 Markdown 编辑器。'))); };
      document.head.append(element);
    });
  }
  function loadMarkdown() {
    if (markdownLoad) return markdownLoad;
    const vendor = '/ui/vendor/cherry-0.11.15/';
    markdownLoad = Promise.all([
      asset('link', 'href', vendor + 'cherry-markdown.min.css'),
      asset('script', 'src', vendor + 'cherry-markdown.core.js')
    ]);
    return markdownLoad;
  }

  function loadSourceEditor() {
    if (!sourceLoad) {
      sourceLoad = asset('script', 'src', '/ui/vendor/source-editor/source-editor.js').catch(error => {
        sourceLoad = undefined;
        throw error;
      });
    }
    return sourceLoad;
  }

  function fenceAfter(line, fence) {
    const marks = line.match(/^ {0,3}(\x60{3,}|~{3,})(.*)$/);
    if (fence) {
      return marks && marks[1][0] === fence[0] && marks[1].length >= fence.length && !marks[2].trim()
        ? undefined : fence;
    }
    return marks && (marks[1][0] !== '\x60' || !marks[2].includes('\x60')) ? marks[1] : undefined;
  }

  function collectHeadings(markdown) {
    const headings = [];
    let fence;
    let fenceQuoteDepth = 0;
    let previous;
    for (const [index, source] of markdown.split('\n').entries()) {
      const quote = source.match(/^(?: {0,3}>[ \t]?)+/);
      const line = quote ? source.slice(quote[0].length) : source;
      const quoteDepth = quote ? quote[0].match(/>/g).length : 0;
      if (fence && quoteDepth >= fenceQuoteDepth) {
        if (quoteDepth === fenceQuoteDepth) fence = fenceAfter(line, fence);
        continue;
      }
      if (fence) fence = undefined;
      fence = fenceAfter(line, fence);
      if (fence) {
        fenceQuoteDepth = quoteDepth;
        previous = undefined;
        continue;
      }
      const atx = line.match(/^ {0,3}(#{1,6})(?!#)[ \t]*(.+)$/);
      const underline = line.match(/^ {0,3}(=+|-+)[ \t]*$/);
      if (atx) {
        const title = atx[2].trim().replace(/(?:^|[ \t]+)#+$/, '').trim();
        if (title) headings.push({level:atx[1].length, line:index + 1, title});
      } else if (underline && previous?.quoteDepth === quoteDepth) {
        headings.push({level:underline[1][0] === '=' ? 1 : 2, line:previous.line, title:previous.title});
      }
      previous = !atx && !underline && /^ {0,3}\S/.test(line) && !/^\s*(?:[*+-]|\d+[.)])[ \t]/.test(line)
        ? {line:index + 1, title:line.trim(), quoteDepth} : undefined;
    }
    return headings;
  }

  function preserveTimelineBody(markdown) {
    const lines = markdown.split('\n');
    let fence;
    let timeline;
    for (let index = 0; index < lines.length; index += 1) {
      const line = lines[index];
      const wasFenced = Boolean(fence);
      fence = fenceAfter(line, fence);
      if (wasFenced) continue;

      if (!timeline) {
        if (/^[ \t]*:::[ \t]*timeline(?:[ \t]|$)/i.test(line)) timeline = {start:index};
      } else if (/^[ \t]*:::[ \t]*$/.test(line)) {
        // Cherry drops everything before the first :: item. In the preview,
        // treat a malformed timeline as ordinary Markdown without moving lines.
        if (!timeline.startsWithItem) lines[timeline.start] = lines[timeline.start].replace(':::', '\\:::');
        timeline = undefined;
      } else if (timeline.startsWithItem === undefined && line.trim()) {
        timeline.startsWithItem = /^[ \t]*::(?!:)/.test(line);
      }
    }
    return lines.join('\n');
  }

  function markdownOptions(katex) {
    return {
      locale: language === 'zh-Hant' ? 'zh_CN' : 'en_US',
      locales: {zh_CN:{fullScreen:'禪模式'}, en_US:language === 'ja' ? japaneseCherry : {fullScreen:'Zen mode'}},
      themeSettings: {mainTheme:'dark'},
      externals: {katex},
      engine: {
        customSyntax: {
          preserveTimelineBody: window.Cherry.createSyntaxHook('preserveTimelineBody', 'sentence', {
            beforeMakeHtml: preserveTimelineBody
          })
        },
        syntax: {
          htmlBlock:false, image:false, mathBlock:{engine:'katex'}, inlineMath:{engine:'katex'},
          codeBlock:{
            mermaid:{showSourceToolbar:true},
            customRenderer:{mermaid:window.aiwTaskDiagram.previewRenderer}
          }
        }
      }
    };
  }

  function lazyKatex(onReady) {
    let load;
    let ready = false;
    return {
      renderToString(source, options) {
        if (ready) return window.katex.renderToString(source, options);
        if (!load) {
          const base = '/ui/vendor/katex-0.19.1/';
          load = Promise.all([
            asset('script', 'src', base + 'katex.min.js'),
            asset('link', 'href', base + 'katex.min.css')
          ]).then(() => {
            ready = true;
            onReady();
          }).catch(() => null);
        }
        const delimiter = options?.displayMode ? '$$' : '$';
        return delimiter + source.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;') + delimiter;
      }
    };
  }

  function mountEditor(rich, value, height, afterChange) {
    let editor;
    editor = new window.Cherry({
      id: rich.id,
      value,
      ...markdownOptions(lazyKatex(() => editor.refreshPreviewer(true))),
      editor: {height, defaultModel: 'editOnly', codemirror:{lineNumbers:true}},
      toolbars: {
        toolbar: [
          'undo', 'redo', '|',
          {bold:['bold','italic','underline','strikethrough','sub','sup','ruby','color','size']},
          'header', 'list', 'quote', 'detail', 'panel', 'timeline', '|',
          {insert:['link','hr','br','code','formula','toc','table','graph']}
        ],
        toolbarRight: ['fullScreen','shortcutKey','search'],
        bubble: ['bold','italic','strikethrough','quote'],
        float: ['table','code','graph'],
        toc: false
      },
      callback: {afterChange}
    });
    return editor;
  }

  function addToolbarButton(toolbar, {label, icon, run}) {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'task-toolbar-icon cherry-toolbar-button';
    button.title = label;
    button.setAttribute('aria-label', label);
    button.innerHTML = icon;
    button.addEventListener('mousedown', event => event.preventDefault());
    button.addEventListener('click', run);
    toolbar.querySelector('.toolbar-left').append(button);
    return button;
  }

  function insertFootnote(cherry) {
    const view = cherry.getCodeMirror();
    const text = view.state.doc.toString();
    const position = view.state.selection.main.to;
    const used = new Set(Array.from(text.matchAll(/\[\^(\d+)\]/g), match => match[1].replace(/^0+/, '') || '0'));
    let number = 1;
    while (used.has(String(number))) number++;
    const reference = `[^${number}]`;
    const ending = position === text.length ? reference : text;
    const separator = ending.endsWith('\n\n') ? '' : ending.endsWith('\n') ? '\n' : '\n\n';
    const definition = `${separator}[^${number}]: `;
    const changes = position === text.length
      ? [{from:position, insert:reference + definition}]
      : [{from:position, insert:reference}, {from:text.length, insert:definition}];
    view.dispatch({changes, selection:{anchor:text.length + reference.length + definition.length},
      userEvent:'input.footnote', scrollIntoView:true});
    view.focus();
  }

  function addEditorModes(rich, cherry, modes, menuBar) {
    const toolbar = rich.querySelector('.cherry-toolbar');
    addToolbarButton(toolbar, {
      label:t('插入腳註'),
      icon:'<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 5h10M4 9h10M4 13h6M4 17h5M16 11l2-1v7m-2 0h4"/></svg>',
      run:() => insertFootnote(cherry),
    });
    (toolbar?.querySelector('.toolbar-right') || toolbar)?.append(modes);
    modes.hidden = false;
    const menuModes = [...menuBar.querySelectorAll('[data-menu-mode]')];
    for (const item of menuModes) {
      item.onclick = () => modes.querySelector(`[data-mode="${item.dataset.menuMode}"]`).click();
    }
    for (const button of modes.querySelectorAll('[data-mode]')) {
      button.onclick = () => {
        cherry.switchModel(button.dataset.mode);
        if (button.dataset.mode !== 'editOnly') cherry.refreshPreviewer();
        for (const item of modes.querySelectorAll('[data-mode]')) {
          item.setAttribute('aria-pressed', String(item === button));
        }
        for (const item of menuModes) {
          item.setAttribute('aria-pressed', String(item.dataset.menuMode === button.dataset.mode));
        }
      };
    }
    prepareShortcutSettings(cherry, menuBar.querySelector('#menu-shortcut-settings'));
    return toolbar;
  }

  function prepareShortcutSettings(cherry, menuItem) {
    const hook = cherry.toolbarRight?.menus.hooks.shortcutKey;
    const trigger = hook?.dom;
    if (!trigger) return;

    const title = t('快捷鍵設定');
    trigger.title = title;
    trigger.tabIndex = 0;
    trigger.setAttribute('role', 'button');
    trigger.setAttribute('aria-label', title);
    const host = document.createElement('div');
    function syncHost() {
      const themes = [...cherry.wrapperDom.classList].filter(name => name.startsWith('theme__'));
      host.className = ['cherry', 'shortcut-settings-host', ...themes].join(' ');
      const fullscreen = document.fullscreenElement;
      const parent = fullscreen && cherry.wrapperDom.parentElement.contains(fullscreen)
        ? fullscreen : cherry.wrapperDom.parentElement;
      if (host.parentElement !== parent) parent.append(host);
    }
    syncHost();
    document.addEventListener('fullscreenchange', syncHost);
    let returnFocus = trigger;
    function toggleFrom(opener) {
      returnFocus = opener;
      hook.onClick();
      preparePanel();
      hook.shortcutKeyConfigPanel.dom.querySelector('.shortcut-settings-close')?.focus();
    }
    menuItem.onclick = () => toggleFrom(document.activeElement);
    trigger.addEventListener('pointerdown', () => { returnFocus = trigger; });
    trigger.addEventListener('keydown', event => {
      if (event.key !== 'Enter' && event.key !== ' ') return;
      event.preventDefault();
      event.stopPropagation();
      toggleFrom(trigger);
    });

    // Cherry creates the panel on the first open. Use its hide method to finish any key edit.
    let prepared = false;
    function preparePanel() {
      const panel = hook.shortcutKeyConfigPanel;
      if (!panel?.dom) return;
      syncHost();
      if (panel.dom.parentElement !== host) host.append(panel.dom);
      if (prepared) return;
      prepared = true;
      const header = document.createElement('div');
      header.className = 'shortcut-settings-header';
      const heading = document.createElement('h2');
      heading.textContent = title;
      const close = document.createElement('button');
      close.type = 'button';
      close.className = 'btn shortcut-settings-close';
      close.textContent = t('關閉');
      close.onclick = () => {
        panel.hide();
        returnFocus.focus();
      };
      header.append(heading, close);
      panel.dom.querySelector('.cherry-shortcut-key-config-panel-inner').prepend(header, window.asuEditorShortcuts.list());
      panel.dom.addEventListener('keydown', event => {
        if (event.key === 'Escape' && !panel.editingItem) {
          event.preventDefault();
          event.stopPropagation();
          close.click();
        }
      });
      if (document.activeElement === returnFocus) close.focus();
    }
    const observer = new MutationObserver(() => { syncHost(); preparePanel(); });
    observer.observe(cherry.wrapperDom, {childList:true, attributes:true, attributeFilter:['class']});
  }

  window.aiwMarkdown = {loadMarkdown, loadSourceEditor, mountEditor, addEditorModes, collectHeadings};
})();
