(() => {
  const {cherryLocale, cherryMessages, t} = window.asuI18n;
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
      locale: cherryLocale,
      locales: {[cherryLocale]:cherryMessages},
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
    const trigger = cherry.toolbarRight?.menus.hooks.shortcutKey?.dom;
    if (!trigger) return;
    trigger.title = t('?????');
    trigger.tabIndex = 0;
    trigger.setAttribute('role', 'button');
    trigger.setAttribute('aria-label', trigger.title);
    trigger.addEventListener('click', event => {
      event.stopImmediatePropagation();
      menuItem.click();
    }, true);
    trigger.addEventListener('keydown', event => {
      if (event.key !== 'Enter' && event.key !== ' ') return;
      event.preventDefault();
      menuItem.click();
    });
  }

  window.aiwMarkdown = {loadMarkdown, loadSourceEditor, mountEditor, addEditorModes, collectHeadings};
})();
